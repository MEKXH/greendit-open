package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	baseURL      = getEnvString("SEED_BASE_URL", "http://192.168.152.1:8080")
	numUsers     = getEnvInt("SEED_USERS", 100)
	numCommunity = getEnvInt("SEED_COMMUNITIES", 100)
	numPosts     = getEnvInt("SEED_POSTS", 100000)
	numWorkers   = getEnvInt("SEED_POST_WORKERS", 50)
	seedRunTag   = buildSeedRunTag(os.Getenv("SEED_USER_PREFIX"))
	postThinkMin = getEnvNonNegativeInt("SEED_POST_THINK_MIN_MS", 0)
	postThinkVar = getEnvNonNegativeInt("SEED_POST_THINK_RANGE_MS", 0)
	postProgress = getEnvInt("SEED_PROGRESS_INTERVAL", 1000)
)

const (
	maxCreateRetries        = 3
	maxRegisterRetries      = 3
	maxLoginRetries         = 3
	communityPreferenceBias = 0.72
	defaultUserPassword     = "Password123!"
)

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		User         struct {
			ID int `json:"id"`
		} `json:"user"`
	} `json:"data"`
}

type CreateCommunityRequest struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type CreatePostRequest struct {
	Title         string         `json:"title"`
	CommunityID   int            `json:"community_id"`
	ContentBlocks []ContentBlock `json:"content_blocks"`
}

type ContentBlock struct {
	Type    string `json:"type"`
	Content string `json:"content"`
}

type IDResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		ID int `json:"id"`
	} `json:"data"`
}

type UserProfile struct {
	Token                string
	UserID               int
	ActivityWeight       int
	PreferredCommunities []int
}

var (
	client       = &http.Client{Timeout: 30 * time.Second}
	tokens       = make([]string, numUsers)
	userIDs      = make([]int, numUsers)
	communityIDs = make([]int, 0, numCommunity)
	postCount    int32
)

func main() {
	fmt.Println("=== Greendit Data Seeder ===")
	fmt.Printf("BaseURL=%s Users=%d Communities=%d Posts=%d Workers=%d\n\n", baseURL, numUsers, numCommunity, numPosts, numWorkers)

	start := time.Now()

	fmt.Println("Step 1: Creating users...")
	createUsers()

	fmt.Println("\nStep 2: Creating communities...")
	createCommunities()

	fmt.Println("\nStep 3: Creating posts...")
	createPosts()

	elapsed := time.Since(start)
	fmt.Printf("\n=== Completed in %v ===\n", elapsed)
	fmt.Printf("Users: %d, Communities: %d, Posts Attempted: %d\n", numUsers, len(communityIDs), postCount)
}

func createUsers() {
	var wg sync.WaitGroup
	var mu sync.Mutex
	successCount := 0

	fmt.Printf("User seed prefix: %s\n", seedRunTag)

	for i := 0; i < numUsers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			username := buildSeedUsername(seedRunTag, idx)
			email := fmt.Sprintf("%s_%05d@test.com", seedRunTag, idx)

			req := RegisterRequest{
				Username: username,
				Email:    email,
				Password: defaultUserPassword,
			}

			status, _, bodyBytes, err := registerWithRetry(req, maxRegisterRetries, nil)
			if err != nil {
				// Seed should be repeatable: on register failure (duplicate or transient), try login existing account.
				fmt.Printf("Failed to register user %s: err=%v status=%d body=%s\n", username, err, status, string(bodyBytes))
			}

			loginReq := LoginRequest{
				Username: username,
				Password: defaultUserPassword,
			}

			authResp, err := loginWithRetry(loginReq, maxLoginRetries)
			if err != nil {
				fmt.Printf("Failed to login user %s after register status=%d: %v\n", username, status, err)
				return
			}

			mu.Lock()
			if authResp.Data.AccessToken != "" {
				tokens[idx] = authResp.Data.AccessToken
				userID := authResp.Data.User.ID
				if userID <= 0 {
					userID = idx + 1
				}
				userIDs[idx] = userID
				successCount++
			}
			mu.Unlock()
		}(i)
	}

	wg.Wait()
	fmt.Printf("Created %d/%d users\n", successCount, numUsers)
}

func createCommunities() {
	var wg sync.WaitGroup
	var mu sync.Mutex
	successCount := int32(0)

	for i := 0; i < numCommunity; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			name := buildCommunityName(seedRunTag, idx)
			req := CreateCommunityRequest{
				Name:        name,
				Title:       fmt.Sprintf("%s Club", communityTopicByIndex(idx)),
				Description: fmt.Sprintf("A place to discuss %s and share experiences.", communityTopicByIndex(idx)),
			}

			token := tokens[idx%len(tokens)]
			if token == "" {
				return
			}

			var resp IDResponse
			if err := postJSON(baseURL+"/api/v1/communities", req, token, &resp); err != nil {
				fmt.Printf("Failed to create community %s: %v\n", name, err)
				return
			}

			if resp.Code == 201 && resp.Data.ID > 0 {
				mu.Lock()
				communityIDs = append(communityIDs, resp.Data.ID)
				mu.Unlock()
				atomic.AddInt32(&successCount, 1)
			}
		}(i)
	}

	wg.Wait()
	fmt.Printf("Created %d/%d communities\n", successCount, numCommunity)
}

func createPosts() {
	if len(communityIDs) == 0 {
		fmt.Println("No communities created; skipping posts.")
		return
	}
	atomic.StoreInt32(&postCount, 0)

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	profiles := buildUserProfiles(tokens, userIDs, communityIDs, r)
	if len(profiles) == 0 {
		fmt.Println("No valid user profiles (missing tokens); skipping posts.")
		return
	}
	fmt.Printf(
		"Post config: profiles=%d communities=%d workers=%d progress=%d think=%d..%dms\n",
		len(profiles),
		len(communityIDs),
		numWorkers,
		postProgress,
		postThinkMin,
		postThinkMin+postThinkVar,
	)

	weights := make([]int, len(profiles))
	for i, p := range profiles {
		weights[i] = p.ActivityWeight
	}

	var wg sync.WaitGroup
	successCount := int32(0)
	errorsCount := int32(0)

	jobs := makePostJobs(numPosts, numWorkers*2)

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			localRand := rand.New(rand.NewSource(time.Now().UnixNano() + int64(workerID)*7919))

			for postIdx := range jobs {
				profile := profiles[weightedChoice(weights, localRand)]
				communityID := pickCommunityID(profile.PreferredCommunities, communityIDs, localRand, communityPreferenceBias)
				title, blocks := generatePostPayload(localRand, communityID)

				req := CreatePostRequest{
					Title:         title,
					CommunityID:   communityID,
					ContentBlocks: blocks,
				}

				if createPostWithRetry(req, profile.Token, localRand) {
					atomic.AddInt32(&successCount, 1)
				} else {
					atomic.AddInt32(&errorsCount, 1)
				}

				count := atomic.AddInt32(&postCount, 1)
				if postProgress > 0 && count%int32(postProgress) == 0 {
					fmt.Printf("Progress: %d/%d posts (ok=%d err=%d)\n", count, numPosts, atomic.LoadInt32(&successCount), atomic.LoadInt32(&errorsCount))
				}

				_ = postIdx
				if postThinkMin > 0 || postThinkVar > 0 {
					think := postThinkMin
					if postThinkVar > 0 {
						think += localRand.Intn(postThinkVar)
					}
					time.Sleep(time.Duration(think) * time.Millisecond)
				}
			}
		}(w)
	}

	wg.Wait()
	fmt.Printf("Created %d posts, %d errors\n", successCount, errorsCount)
}

func buildUserProfiles(tokens []string, ids []int, communities []int, r *rand.Rand) []UserProfile {
	profiles := make([]UserProfile, 0, len(tokens))
	if len(communities) == 0 {
		return profiles
	}

	for i := range tokens {
		if tokens[i] == "" {
			continue
		}

		weight := 1 + r.Intn(6)
		if r.Float64() < 0.15 {
			weight += 6
		}

		preferCount := 1 + r.Intn(minInt(4, len(communities)))
		perm := r.Perm(len(communities))
		preferred := make([]int, 0, preferCount)
		for j := 0; j < preferCount; j++ {
			preferred = append(preferred, communities[perm[j]])
		}

		profiles = append(profiles, UserProfile{
			Token:                tokens[i],
			UserID:               ids[i],
			ActivityWeight:       weight,
			PreferredCommunities: preferred,
		})
	}

	return profiles
}

func weightedChoice(weights []int, r *rand.Rand) int {
	total := 0
	for _, w := range weights {
		if w > 0 {
			total += w
		}
	}
	if total <= 0 {
		return 0
	}

	pick := r.Intn(total)
	cursor := 0
	for i, w := range weights {
		if w <= 0 {
			continue
		}
		cursor += w
		if pick < cursor {
			return i
		}
	}
	return len(weights) - 1
}

func pickCommunityID(preferred []int, all []int, r *rand.Rand, preferenceBias float64) int {
	if len(all) == 0 {
		return 0
	}

	if len(preferred) > 0 && r.Float64() < preferenceBias {
		return preferred[r.Intn(len(preferred))]
	}
	return all[r.Intn(len(all))]
}

func generatePostPayload(r *rand.Rand, communityID int) (string, []ContentBlock) {
	topics := []string{
		"学习效率", "健身习惯", "通勤装备", "副业尝试", "阅读计划",
		"摄影练习", "代码重构", "旅行预算", "做饭技巧", "游戏体验",
	}
	titleTemplates := []string{
		"最近在 %s 上踩过哪些坑？",
		"关于 %s，我总结了 3 个实用方法",
		"%s 这件事，大家一般怎么安排？",
		"分享一个我在 %s 上的低成本方案",
		"%s 做了两周，数据有点意思",
	}
	bodyTemplates := []string{
		"这两周我一直在尝试%s，最明显的变化是节奏更稳定了。这里想听听大家的经验，尤其是新手阶段最该避免的错误。",
		"我把%s拆成了几个小步骤：先定目标，再做复盘，最后看数据。现在遇到的问题是持续性不足，有没有更好的方法？",
		"最近在社区里看到很多人讨论%s，我按自己的情况做了一个简化版本，效果比想象中好，但还有不少细节没优化。",
		"记录一下我在%s上的尝试：时间投入不大，但回报还不错。欢迎补充你们的做法，我想继续迭代这个流程。",
	}

	topic := topics[r.Intn(len(topics))]
	title := fmt.Sprintf(titleTemplates[r.Intn(len(titleTemplates))], topic)
	body := fmt.Sprintf(bodyTemplates[r.Intn(len(bodyTemplates))], topic)
	body = fmt.Sprintf("[社区 %d] %s", communityID, body)

	return title, []ContentBlock{
		{Type: "text", Content: body},
	}
}

func createPostWithRetry(req CreatePostRequest, token string, r *rand.Rand) bool {
	for attempt := 0; attempt <= maxCreateRetries; attempt++ {
		status, resp, _, err := callAPIWithStatus("POST", baseURL+"/api/v1/posts", req, token)
		if err == nil && resp.Code == 201 {
			return true
		}

		if attempt == maxCreateRetries {
			return false
		}

		if status == http.StatusTooManyRequests || status >= 500 || err != nil {
			backoff := time.Duration((attempt+1)*(attempt+1)*120+r.Intn(160)) * time.Millisecond
			time.Sleep(backoff)
			continue
		}

		return false
	}
	return false
}

func postJSON(url string, body interface{}, token string, out interface{}) error {
	_, _, bodyBytes, err := callAPIWithStatus("POST", url, body, token)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(bodyBytes, out); err != nil {
		return err
	}
	return nil
}

type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func callAPI(method, url string, body interface{}, token string) (IDResponse, error) {
	var resp IDResponse
	_, decoded, _, err := callAPIWithStatus(method, url, body, token)
	if err != nil {
		return resp, err
	}
	return decoded, nil
}

func callAPIWithStatus(method, url string, body interface{}, token string) (int, IDResponse, []byte, error) {
	var resp IDResponse
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return 0, resp, nil, err
	}

	httpReq, err := http.NewRequest(method, url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return 0, resp, nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	if token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+token)
	}

	httpResp, err := client.Do(httpReq)
	if err != nil {
		return 0, resp, nil, err
	}
	defer httpResp.Body.Close()

	bodyBytes, _ := io.ReadAll(httpResp.Body)
	_ = json.Unmarshal(bodyBytes, &resp)

	if resp.Code != 201 && resp.Code != 200 {
		fmt.Printf("API Error: %s status=%d body=%s\n", httpReq.URL.Path, httpResp.StatusCode, string(bodyBytes))
	}
	return httpResp.StatusCode, resp, bodyBytes, nil
}

func getEnvString(key string, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(v)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func getEnvNonNegativeInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(v)
	if err != nil || parsed < 0 {
		return fallback
	}
	return parsed
}

func communityTopicByIndex(i int) string {
	topics := []string{
		"Technology", "Fitness", "Movies", "Music", "Travel",
		"Food", "Books", "Gaming", "Design", "Photography",
	}
	return topics[i%len(topics)]
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func makePostJobs(total int, buffer int) <-chan int {
	if buffer <= 0 {
		buffer = 1
	}
	jobs := make(chan int, buffer)
	go func() {
		for i := 0; i < total; i++ {
			jobs <- i
		}
		close(jobs)
	}()
	return jobs
}

func buildSeedRunTag(raw string) string {
	const maxTagLen = 6
	if raw != "" {
		return normalizeRunTag(raw, maxTagLen)
	}
	return normalizeRunTag(strconv.FormatInt(time.Now().UnixNano(), 36), maxTagLen)
}

func buildSeedUsername(runTag string, idx int) string {
	// RegisterRequest username constraint: max 20
	// Format: u_<tag>_<5-digit-index> => max 15 chars when tag<=6
	return fmt.Sprintf("u_%s_%05d", runTag, idx)
}

func buildCommunityName(runTag string, idx int) string {
	// community name max 50, this format is compact and deterministic.
	return fmt.Sprintf("comm_%s_%04d", runTag, idx)
}

func normalizeRunTag(raw string, maxLen int) string {
	if maxLen <= 0 {
		maxLen = 6
	}
	cleaned := make([]rune, 0, len(raw))
	for _, r := range raw {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			cleaned = append(cleaned, r)
		}
	}
	tag := string(cleaned)
	if len(tag) == 0 {
		tag = "seed"
	}
	if len(tag) <= maxLen {
		return strings.ToLower(tag)
	}

	sum := sha1.Sum([]byte(tag))
	hex := fmt.Sprintf("%x", sum[:])
	return hex[:maxLen]
}

func loginWithRetry(loginReq LoginRequest, maxRetry int) (AuthResponse, error) {
	var authResp AuthResponse
	var lastErr error
	for attempt := 0; attempt <= maxRetry; attempt++ {
		err := postJSON(baseURL+"/api/v1/auth/login", loginReq, "", &authResp)
		if err == nil && authResp.Data.AccessToken != "" {
			return authResp, nil
		}
		if err != nil {
			lastErr = err
		}
		if attempt < maxRetry {
			time.Sleep(time.Duration((attempt+1)*120) * time.Millisecond)
		}
	}
	if lastErr != nil {
		return authResp, lastErr
	}
	return authResp, fmt.Errorf("login failed after retries")
}

func shouldRetryRegister(status int, err error) bool {
	if err != nil {
		return true
	}
	return status == http.StatusTooManyRequests || status >= http.StatusInternalServerError
}

func registerWithRetry(req RegisterRequest, maxRetry int, sleepFn func(time.Duration)) (int, IDResponse, []byte, error) {
	if sleepFn == nil {
		sleepFn = time.Sleep
	}

	var lastStatus int
	var lastResp IDResponse
	var lastBody []byte
	var lastErr error

	for attempt := 0; attempt <= maxRetry; attempt++ {
		status, resp, bodyBytes, err := callAPIWithStatus("POST", baseURL+"/api/v1/auth/register", req, "")
		lastStatus = status
		lastResp = resp
		lastBody = bodyBytes
		lastErr = err

		if err == nil && (status == http.StatusCreated || status == http.StatusOK || status == http.StatusConflict) {
			return status, resp, bodyBytes, nil
		}

		if attempt == maxRetry || !shouldRetryRegister(status, err) {
			if err != nil {
				return status, resp, bodyBytes, err
			}
			return status, resp, bodyBytes, fmt.Errorf("register failed status=%d", status)
		}

		backoff := time.Duration((attempt+1)*(attempt+1)*120) * time.Millisecond
		sleepFn(backoff)
	}

	if lastErr != nil {
		return lastStatus, lastResp, lastBody, lastErr
	}
	return lastStatus, lastResp, lastBody, fmt.Errorf("register failed status=%d", lastStatus)
}
