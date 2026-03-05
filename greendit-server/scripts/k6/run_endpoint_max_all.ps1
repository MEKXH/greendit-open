param(
    [string]$BaseUrl = $(if ($env:BASE_URL) { $env:BASE_URL } else { "http://localhost:8080" }),
    [string]$RateStages = $(if ($env:RATE_STAGES) { $env:RATE_STAGES } else { "20s:100,20s:200,20s:400" }),
    [int]$PreAllocatedVUs = $(if ($env:PRE_ALLOCATED_VUS) { [int]$env:PRE_ALLOCATED_VUS } else { 200 }),
    [int]$MaxVUs = $(if ($env:MAX_VUS) { [int]$env:MAX_VUS } else { 2000 }),
    [string]$HttpTimeout = $(if ($env:HTTP_TIMEOUT) { $env:HTTP_TIMEOUT } else { "10s" }),
    [string]$ReportDir = "reports/k6/endpoint-max-all",
    [switch]$DryRun
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$script:RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
Push-Location $script:RepoRoot

try {
    if (-not (Get-Command k6 -ErrorAction SilentlyContinue)) {
        throw "k6 command not found in PATH"
    }

    $BaseUrl = $BaseUrl.TrimEnd("/")
    New-Item -ItemType Directory -Path $ReportDir -Force | Out-Null

    function Get-HttpResult {
        param(
            [string]$Method,
            [string]$Url,
            [hashtable]$Body,
            [string]$Token = ""
        )

        $headers = @{}
        if ($Token) {
            $headers["Authorization"] = "Bearer $Token"
        }

        $payload = $null
        if ($null -ne $Body) {
            $payload = $Body | ConvertTo-Json -Depth 20 -Compress
        }

        $statusCode = 0
        $text = ""
        try {
            $resp = Invoke-WebRequest -Method $Method -Uri $Url -Headers $headers -ContentType "application/json" -Body $payload -TimeoutSec 30
            $statusCode = [int]$resp.StatusCode
            $text = $resp.Content
        } catch {
            if ($_.Exception.Response) {
                $statusCode = [int]$_.Exception.Response.StatusCode
                $stream = $_.Exception.Response.GetResponseStream()
                if ($stream) {
                    $reader = New-Object System.IO.StreamReader($stream)
                    $text = $reader.ReadToEnd()
                    $reader.Dispose()
                }
            } else {
                throw
            }
        }

        $json = $null
        if ($text) {
            try {
                $json = $text | ConvertFrom-Json
            } catch {
                $json = $null
            }
        }

        return @{
            StatusCode = $statusCode
            BodyText   = $text
            Json       = $json
        }
    }

    function Ensure-User {
        param(
            [string]$PreferredUsername,
            [string]$PreferredPassword,
            [string]$Prefix
        )

        if (-not $PreferredPassword) {
            $PreferredPassword = if ($env:ALL_API_AUTO_PASSWORD) { $env:ALL_API_AUTO_PASSWORD } else { "Password123!" }
        }

        if (-not $PreferredUsername) {
            $suffix = Get-Random -Minimum 100000 -Maximum 999999
            $PreferredUsername = "$Prefix$suffix"

            $register = Get-HttpResult -Method "POST" -Url "$BaseUrl/api/v1/auth/register" -Body @{
                username = $PreferredUsername
                email    = "$PreferredUsername@k6.local"
                password = $PreferredPassword
            }
            if ($register.StatusCode -ne 201) {
                throw "failed to register seed user: username=$PreferredUsername status=$($register.StatusCode)"
            }
        }

        $login = Get-HttpResult -Method "POST" -Url "$BaseUrl/api/v1/auth/login" -Body @{
            username = $PreferredUsername
            password = $PreferredPassword
        }
        if ($login.StatusCode -ne 200) {
            throw "failed to login seed user: username=$PreferredUsername status=$($login.StatusCode)"
        }

        $token = [string]$login.Json.data.access_token
        $refreshToken = [string]$login.Json.data.refresh_token
        if (-not $token) {
            throw "login succeeded but access token missing: username=$PreferredUsername"
        }

        $profile = Get-HttpResult -Method "GET" -Url "$BaseUrl/api/v1/auth/profile" -Body $null -Token $token
        if ($profile.StatusCode -ne 200) {
            throw "failed to get profile: username=$PreferredUsername status=$($profile.StatusCode)"
        }
        $id = [int]$profile.Json.data.id

        return @{
            username = $PreferredUsername
            password = $PreferredPassword
            id = $id
            token = $token
            refresh_token = $refreshToken
        }
    }

    function Resolve-PathAndPrefix {
        param(
            [string]$Method,
            [string]$SwaggerPath,
            [hashtable]$ctx
        )

        $path = $SwaggerPath
        switch -Regex ($SwaggerPath) {
            "^/posts/\{id\}($|/)" { $path = $path -replace "\{id\}", [string]$ctx.post_id; break }
            "^/comments/\{id\}($|/)" { $path = $path -replace "\{id\}", [string]$ctx.comment_id; break }
            "^/tags/\{id\}($|/)" { $path = $path -replace "\{id\}", [string]$ctx.tag_id; break }
            "^/messages/\{id\}($|/)" { $path = $path -replace "\{id\}", [string]$ctx.message_id; break }
            "^/notifications/\{id\}($|/)" { $path = $path -replace "\{id\}", [string]$ctx.notification_id; break }
            "^/users/posts/\{id\}/" { $path = $path -replace "\{id\}", [string]$ctx.post_id; break }
            default { }
        }

        $path = $path -replace "\{name\}", [string]$ctx.community_name
        $path = $path -replace "\{username\}", [string]$ctx.user2.username
        $path = $path -replace "\{user_id\}", [string]$ctx.user2.id

        if ($path -match "\{[^\}]+\}") {
            return $null
        }

        if ($SwaggerPath -in @("/health", "/livez", "/readyz")) {
            return $path
        }
        return "/api/v1$path"
    }

    function Get-OperationPlan {
        param(
            [string]$Method,
            [string]$SwaggerPath,
            [hashtable]$ctx
        )

        $operationKey = "$Method $SwaggerPath"
        $endpointPath = Resolve-PathAndPrefix -Method $Method -SwaggerPath $SwaggerPath -ctx $ctx

        $plan = [ordered]@{
            Key = $operationKey
            Method = $Method
            SwaggerPath = $SwaggerPath
            EndpointPath = $endpointPath
            Expected = switch ($Method) {
                "GET" { "200" }
                "POST" { "200,201" }
                "PUT" { "200" }
                "DELETE" { "200,204" }
                default { "200" }
            }
            Auth = "user1"
            Body = $null
            RateStages = $RateStages
            Skip = $null
        }

        $publicOps = @(
            "GET /health",
            "GET /livez",
            "GET /readyz",
            "GET /communities",
            "GET /communities/{name}",
            "GET /communities/{name}/posts",
            "GET /posts",
            "GET /posts/{id}",
            "GET /posts/{id}/comments",
            "GET /tags/popular",
            "GET /tags/search",
            "GET /users/{username}",
            "GET /users/{username}/posts",
            "GET /users/{username}/comments",
            "POST /auth/login",
            "POST /auth/register",
            "GET /upload/supported-types"
        )
        if ($publicOps -contains $operationKey) {
            $plan.Auth = "none"
        }

        switch ($operationKey) {
            "GET /posts" { $plan.EndpointPath = "/api/v1/posts?limit=20"; break }
            "GET /communities" { $plan.EndpointPath = "/api/v1/communities?limit=20"; break }
            "GET /tags/search" { $plan.EndpointPath = "/api/v1/tags/search?q=k6"; break }
            "GET /messages/search" { $plan.EndpointPath = "/api/v1/messages/search?keyword=k6"; break }
            "GET /notifications" { $plan.EndpointPath = "/api/v1/notifications?limit=20"; break }
            "GET /messages/connect" { $plan.Skip = "websocket endpoint"; break }
            "POST /upload/file" { $plan.Skip = "multipart endpoint not supported by endpoint_max.js"; break }
            "POST /upload/image" { $plan.Skip = "multipart endpoint not supported by endpoint_max.js"; break }
            "GET /admin/communities" {
                if ($ctx.admin -and $ctx.admin.token) {
                    $plan.Auth = "admin"
                } else {
                    $plan.Skip = "missing admin credentials (ADMIN_USERNAME/ADMIN_PASSWORD)"
                }
                break
            }
            "POST /auth/login" {
                $plan.Auth = "none"
                $plan.Expected = "200"
                $plan.Body = @{
                    username = $ctx.user1.username
                    password = $ctx.user1.password
                }
                break
            }
            "POST /auth/register" {
                $suffix = Get-Random -Minimum 100000 -Maximum 999999
                $username = "k6reg$suffix"
                $plan.Auth = "none"
                $plan.Expected = "201,400"
                $plan.Body = @{
                    username = $username
                    email = "$username@k6.local"
                    password = "Password123!"
                }
                break
            }
            "POST /auth/refresh" {
                $plan.Auth = "none"
                $plan.Expected = "200,401"
                $plan.Body = @{ refresh_token = $ctx.user1.refresh_token }
                break
            }
            "POST /auth/logout" {
                $plan.Expected = "200,401"
                $plan.Body = @{ refresh_token = $ctx.user1.refresh_token }
                break
            }
            "POST /communities" {
                $plan.Expected = "201,400,409"
                $plan.Body = @{
                    name = "k6one$($ctx.run_suffix)"
                    title = "k6 one click community"
                    description = "k6 endpoint ceiling test"
                }
                break
            }
            "PUT /communities/{name}" {
                $plan.Body = @{
                    title = "k6 updated title $($ctx.run_suffix)"
                    description = "k6 updated description"
                }
                break
            }
            "POST /communities/{name}/subscribe" {
                $plan.Auth = "user2"
                $plan.Expected = "200,400,404"
                $plan.Body = @{ notification_enabled = $true }
                break
            }
            "DELETE /communities/{name}/unsubscribe" {
                $plan.Auth = "user2"
                $plan.Expected = "200,204,400,404"
                break
            }
            "PUT /communities/{name}/subscription/settings" {
                $plan.Auth = "user2"
                $plan.Expected = "200,400,404"
                $plan.Body = @{ notification_enabled = $false }
                break
            }
            "POST /posts" {
                $plan.Expected = "201,400"
                $plan.Body = @{
                    title = "k6 endpoint max post $($ctx.run_suffix)"
                    community_id = $ctx.community_id
                    content_blocks = @(@{ type = "text"; content = "k6 post content" })
                }
                break
            }
            "PUT /posts/{id}" {
                $plan.Body = @{ title = "k6 updated post $($ctx.run_suffix)" }
                break
            }
            "POST /posts/{id}/comments" {
                $plan.Auth = "user2"
                $plan.Expected = "201,400,404"
                $plan.Body = @{ content = "k6 comment $($ctx.run_suffix)" }
                break
            }
            "POST /posts/{id}/vote" {
                $plan.Auth = "user2"
                $plan.Expected = "200,400,409,404"
                $plan.Body = @{ vote_type = 1 }
                break
            }
            "POST /comments/{id}/vote" {
                $plan.Expected = "200,400,409,404"
                $plan.Body = @{ vote_type = 1 }
                break
            }
            "PUT /comments/{id}" {
                $plan.Expected = "200,400,403,404"
                $plan.Body = @{ content = "k6 updated comment $($ctx.run_suffix)" }
                break
            }
            "DELETE /comments/{id}" {
                $plan.Expected = "200,204,403,404"
                break
            }
            "POST /tags" {
                $plan.Expected = "201,400,409"
                $plan.Body = @{
                    name = "k6tag$($ctx.run_suffix)"
                    description = "k6 tag"
                }
                break
            }
            "PUT /tags/{id}" {
                $plan.Expected = "200,400,404"
                $plan.Body = @{ description = "k6 tag updated" }
                break
            }
            "POST /messages" {
                $plan.Expected = "200,201,400"
                $plan.Body = @{
                    recipient_id = $ctx.user2.id
                    subject = "k6 message"
                    content = "k6 message content"
                }
                break
            }
            "POST /messages/send" {
                $plan.Expected = "200,201,400"
                $plan.Body = @{
                    recipient_id = $ctx.user2.id
                    subject = "k6 message send"
                    content = "k6 message send content"
                }
                break
            }
            "POST /messages/{id}/revoke" {
                $plan.Expected = "200,400,404"
                $plan.Body = @{}
                break
            }
            "POST /messages/batch/revoke" {
                $plan.Expected = "200,400"
                $plan.Body = @{ message_ids = @($ctx.message_id) }
                break
            }
            "POST /messages/bulk/delete" {
                $plan.Expected = "200,400"
                $plan.Body = @{ message_ids = @($ctx.message_id) }
                break
            }
            "POST /messages/bulk/read" {
                $plan.Expected = "200,400"
                $plan.Body = @{ message_ids = @($ctx.message_id) }
                break
            }
            "PUT /messages/{id}/read" {
                $plan.Expected = "200,400,404"
                $plan.Body = @{}
                break
            }
            "PUT /messages/conversation/{user_id}/read" {
                $plan.Expected = "200,400,404"
                $plan.Body = @{}
                break
            }
            "POST /notifications/broadcast" {
                if ($ctx.admin -and $ctx.admin.token) {
                    $plan.Auth = "admin"
                    $plan.Expected = "200,201,400"
                    $plan.Body = @{
                        title = "k6 broadcast"
                        content = "k6 broadcast content"
                        notification_type = "system"
                    }
                } else {
                    $plan.Skip = "missing admin credentials (ADMIN_USERNAME/ADMIN_PASSWORD)"
                }
                break
            }
            "POST /notifications/read-all" { $plan.Body = @{}; break }
            "POST /notifications/bulk/read" {
                $plan.Expected = "200,400"
                $plan.Body = @{ notification_ids = @($ctx.notification_id) }
                break
            }
            "POST /notifications/bulk/delete" {
                $plan.Expected = "200,400"
                $plan.Body = @{ notification_ids = @($ctx.notification_id) }
                break
            }
            "PUT /notifications/{id}/read" {
                $plan.Expected = "200,400,404"
                $plan.Body = @{}
                break
            }
            "PUT /notifications/settings" {
                $plan.Body = @{ settings = @{ push_notifications = $false } }
                break
            }
            "DELETE /notifications/{id}" { $plan.Expected = "200,204,404"; break }
            "POST /users/{username}/follow" { $plan.Expected = "200,400,404,409"; break }
            "POST /users/{username}/unfollow" { $plan.Expected = "200,400,404"; break }
            "POST /users/posts/{id}/save" { $plan.Expected = "200,400,404"; break }
            "DELETE /users/posts/{id}/unsave" { $plan.Expected = "200,204,400,404"; break }
            "DELETE /upload/delete" {
                $plan.Expected = "200,400,404"
                $plan.Body = @{ url = "https://example.com/not-exists.png" }
                break
            }
            "PUT /users/profile" { $plan.Body = @{ bio = "k6 profile $($ctx.run_suffix)" }; break }
            "PUT /users/privacy" { $plan.Body = @{ show_email = $false }; break }
            default { }
        }

        if (-not $plan.EndpointPath) {
            $plan.Skip = "missing path variable seed data"
        }
        return [PSCustomObject]$plan
    }

    function Read-Metric {
        param($summary, [string]$metric, [string]$field)
        if (-not $summary -or -not $summary.metrics) { return $null }
        $m = $summary.metrics.$metric
        if (-not $m -or -not $m.values) { return $null }
        return $m.values.$field
    }

    Write-Host "[1/4] Preparing seed users and resources..."
    if ($DryRun) {
        $ctx = @{
            run_suffix = "dryrun"
            user1 = @{ username = "user1"; password = "Password123!"; id = 101; token = "dryrun-token-user1"; refresh_token = "dryrun-refresh-user1" }
            user2 = @{ username = "user2"; password = "Password123!"; id = 102; token = "dryrun-token-user2"; refresh_token = "dryrun-refresh-user2" }
            admin = @{ username = "admin"; password = "Password123!"; id = 1; token = "dryrun-token-admin"; refresh_token = "dryrun-refresh-admin" }
            community_name = "k6suitex"
            community_id = 1001
            post_id = 2001
            comment_id = 3001
            tag_id = 4001
            message_id = 5001
            notification_id = 6001
        }
    } else {
        $user1 = Ensure-User -PreferredUsername $env:ALL_API_USER1 -PreferredPassword $env:ALL_API_PASS1 -Prefix "k6u1"
        $user2 = Ensure-User -PreferredUsername $env:ALL_API_USER2 -PreferredPassword $env:ALL_API_PASS2 -Prefix "k6u2"

        $admin = $null
        if ($env:ADMIN_USERNAME -and $env:ADMIN_PASSWORD) {
            try {
                $admin = Ensure-User -PreferredUsername $env:ADMIN_USERNAME -PreferredPassword $env:ADMIN_PASSWORD -Prefix "admin"
            } catch {
                Write-Warning "admin login failed, admin endpoints will be skipped: $($_.Exception.Message)"
                $admin = $null
            }
        }

        $runSuffix = (Get-Date -Format "HHmmss")
        $communityName = "k6suite$runSuffix"

        $createCommunity = Get-HttpResult -Method "POST" -Url "$BaseUrl/api/v1/communities" -Token $user1.token -Body @{
            name = $communityName
            title = "k6 suite community"
            description = "k6 suite community"
        }
        if ($createCommunity.StatusCode -ne 201) {
            throw "failed to create seed community: status=$($createCommunity.StatusCode)"
        }
        $communityId = [int]$createCommunity.Json.data.id

        $createPost = Get-HttpResult -Method "POST" -Url "$BaseUrl/api/v1/posts" -Token $user1.token -Body @{
            title = "k6 suite post $runSuffix"
            community_id = $communityId
            content_blocks = @(@{ type = "text"; content = "k6 suite post content" })
        }
        if ($createPost.StatusCode -ne 201) {
            throw "failed to create seed post: status=$($createPost.StatusCode)"
        }
        $postId = [int]$createPost.Json.data.id

        $createComment = Get-HttpResult -Method "POST" -Url "$BaseUrl/api/v1/posts/$postId/comments" -Token $user2.token -Body @{
            content = "k6 suite comment $runSuffix"
        }
        $commentId = if ($createComment.StatusCode -eq 201) { [int]$createComment.Json.data.id } else { 0 }

        $createTag = Get-HttpResult -Method "POST" -Url "$BaseUrl/api/v1/tags" -Token $user1.token -Body @{
            name = "k6seedtag$runSuffix"
            description = "k6 seed tag"
        }
        $tagId = if ($createTag.StatusCode -eq 201) { [int]$createTag.Json.data.id } else { 0 }

        $sendMessage = Get-HttpResult -Method "POST" -Url "$BaseUrl/api/v1/messages" -Token $user1.token -Body @{
            recipient_id = $user2.id
            subject = "k6 seed msg $runSuffix"
            content = "k6 seed msg content"
        }
        $messageId = if ($sendMessage.Json -and $sendMessage.Json.data -and $sendMessage.Json.data.id) { [int]$sendMessage.Json.data.id } else { 0 }

        $user2Post = Get-HttpResult -Method "POST" -Url "$BaseUrl/api/v1/posts" -Token $user2.token -Body @{
            title = "k6 notify seed post $runSuffix"
            community_id = $communityId
            content_blocks = @(@{ type = "text"; content = "k6 notify seed post content" })
        }
        if ($user2Post.StatusCode -eq 201) {
            $user2PostId = [int]$user2Post.Json.data.id
            [void](Get-HttpResult -Method "POST" -Url "$BaseUrl/api/v1/posts/$user2PostId/vote" -Token $user1.token -Body @{ vote_type = 1 })
        }

        $listNotifications = Get-HttpResult -Method "GET" -Url "$BaseUrl/api/v1/notifications?limit=1" -Token $user2.token -Body $null
        $notificationId = 0
        if ($listNotifications.Json -and $listNotifications.Json.data -and $listNotifications.Json.data.Count -gt 0) {
            $notificationId = [int]$listNotifications.Json.data[0].id
        }

        $ctx = @{
            run_suffix = $runSuffix
            user1 = $user1
            user2 = $user2
            admin = $admin
            community_name = $communityName
            community_id = $communityId
            post_id = $postId
            comment_id = $commentId
            tag_id = $tagId
            message_id = $messageId
            notification_id = $notificationId
        }
    }

    Write-Host "[2/4] Building endpoint sequence from docs/swagger.json ..."
    $doc = Get-Content -Raw "docs/swagger.json" | ConvertFrom-Json
    $operations = @()
    foreach ($p in $doc.paths.PSObject.Properties) {
        foreach ($m in $p.Value.PSObject.Properties) {
            $method = $m.Name.ToUpper()
            if ($method -in @("GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS", "HEAD")) {
                $operations += [PSCustomObject]@{
                    Method = $method
                    SwaggerPath = $p.Name
                }
            }
        }
    }
    $operations = $operations | Sort-Object Method, SwaggerPath

    $resultRows = @()
    $index = 0
    foreach ($op in $operations) {
        $index++
        $plan = Get-OperationPlan -Method $op.Method -SwaggerPath $op.SwaggerPath -ctx $ctx
        $safeKey = ($plan.Key -replace "[^a-zA-Z0-9]+", "_").Trim("_").ToLower()
        $summaryPath = Join-Path $ReportDir "$safeKey-summary.json"
        $metricsPath = Join-Path $ReportDir "$safeKey-metrics.json"

        if ($plan.Skip) {
            Write-Host ("[{0}/{1}] SKIP {2} => {3}" -f $index, $operations.Count, $plan.Key, $plan.Skip)
            $resultRows += [PSCustomObject]@{
                operation = $plan.Key
                endpoint = $plan.EndpointPath
                status = "skipped"
                reason = $plan.Skip
                k6_exit = ""
                req_rate = ""
                p95_ms = ""
                p99_ms = ""
                failed_rate = ""
                success_rate = ""
                summary = ""
            }
            continue
        }

        $authMode = "none"
        $bearerToken = ""
        switch ($plan.Auth) {
            "user1" { $authMode = "bearer"; $bearerToken = [string]$ctx.user1.token; break }
            "user2" { $authMode = "bearer"; $bearerToken = [string]$ctx.user2.token; break }
            "admin" { $authMode = "bearer"; $bearerToken = if ($ctx.admin) { [string]$ctx.admin.token } else { "" }; break }
            default { $authMode = "none"; $bearerToken = "" }
        }

        $envPairs = @(
            "BASE_URL=$BaseUrl",
            "METHOD=$($plan.Method)",
            "ENDPOINT_PATH=$($plan.EndpointPath)",
            "EXPECTED_STATUSES=$($plan.Expected)",
            "RATE_STAGES=$($plan.RateStages)",
            "PRE_ALLOCATED_VUS=$PreAllocatedVUs",
            "MAX_VUS=$MaxVUs",
            "HTTP_TIMEOUT=$HttpTimeout",
            "AUTH_MODE=$authMode",
            "MAX_UNEXPECTED_STATUS=0",
            "MAX_THROTTLED_STATUS=0"
        )
        if ($bearerToken) {
            $envPairs += "BEARER_TOKEN=$bearerToken"
        }
        if ($null -ne $plan.Body) {
            $bodyJson = $plan.Body | ConvertTo-Json -Depth 20 -Compress
            $envPairs += "BODY_JSON=$bodyJson"
        }

        $args = @("run")
        foreach ($pair in $envPairs) {
            $args += @("-e", $pair)
        }
        $args += "--summary-export=$summaryPath"
        $args += "--out"
        $args += "json=$metricsPath"
        $args += "scripts/k6/endpoint_max.js"

        Write-Host ("[{0}/{1}] RUN  {2}" -f $index, $operations.Count, $plan.Key)
        if ($DryRun) {
            Write-Host ("         DRY-RUN k6 {0}" -f ($args -join " "))
            $resultRows += [PSCustomObject]@{
                operation = $plan.Key
                endpoint = $plan.EndpointPath
                status = "dry-run"
                reason = ""
                k6_exit = ""
                req_rate = ""
                p95_ms = ""
                p99_ms = ""
                failed_rate = ""
                success_rate = ""
                summary = $summaryPath
            }
            continue
        }

        & k6 @args
        $exitCode = $LASTEXITCODE

        $summary = $null
        if (Test-Path $summaryPath) {
            $summary = Get-Content -Raw $summaryPath | ConvertFrom-Json
        }

        $reqRate = Read-Metric -summary $summary -metric "http_reqs" -field "rate"
        $p95 = Read-Metric -summary $summary -metric "http_req_duration" -field "p(95)"
        $p99 = Read-Metric -summary $summary -metric "http_req_duration" -field "p(99)"
        $failedRate = Read-Metric -summary $summary -metric "http_req_failed" -field "rate"
        $successRate = Read-Metric -summary $summary -metric "endpoint_success_rate" -field "rate"

        $status = if ($exitCode -eq 0) { "ok" } else { "failed" }
        $reason = if ($exitCode -eq 0) { "" } else { "k6 exit code $exitCode (likely thresholds failed)" }

        $resultRows += [PSCustomObject]@{
            operation = $plan.Key
            endpoint = $plan.EndpointPath
            status = $status
            reason = $reason
            k6_exit = $exitCode
            req_rate = if ($null -ne $reqRate) { [math]::Round([double]$reqRate, 2) } else { "" }
            p95_ms = if ($null -ne $p95) { [math]::Round([double]$p95, 2) } else { "" }
            p99_ms = if ($null -ne $p99) { [math]::Round([double]$p99, 2) } else { "" }
            failed_rate = if ($null -ne $failedRate) { [math]::Round([double]$failedRate, 5) } else { "" }
            success_rate = if ($null -ne $successRate) { [math]::Round([double]$successRate, 5) } else { "" }
            summary = $summaryPath
        }
    }

    Write-Host "[3/4] Writing aggregate reports ..."
    $csvPath = Join-Path $ReportDir "endpoint-max-all-results.csv"
    $mdPath = Join-Path $ReportDir "endpoint-max-all-results.md"

    $resultRows | Export-Csv -Path $csvPath -NoTypeInformation -Encoding UTF8

    $okCount = @($resultRows | Where-Object { $_.status -eq "ok" }).Count
    $failedCount = @($resultRows | Where-Object { $_.status -eq "failed" }).Count
    $skippedCount = @($resultRows | Where-Object { $_.status -eq "skipped" }).Count
    $dryRunCount = @($resultRows | Where-Object { $_.status -eq "dry-run" }).Count

    $topByRate = $resultRows |
        Where-Object { $_.status -eq "ok" -and $_.req_rate -ne "" } |
        Sort-Object {[double]$_.req_rate} -Descending |
        Select-Object -First 20

    $md = @()
    $md += "# Endpoint Max All Results"
    $md += ""
    $md += "- Base URL: ``$BaseUrl``"
    $md += "- Total: $($resultRows.Count)"
    $md += "- OK: $okCount"
    $md += "- Failed: $failedCount"
    $md += "- Skipped: $skippedCount"
    if ($dryRunCount -gt 0) {
        $md += "- DryRun: $dryRunCount"
    }
    $md += ""
    $md += "## Top 20 by req/s"
    $md += ""
    $md += "| Operation | req/s | p95(ms) | p99(ms) | failed_rate | success_rate |"
    $md += "|---|---:|---:|---:|---:|---:|"
    foreach ($row in $topByRate) {
        $md += "| $($row.operation) | $($row.req_rate) | $($row.p95_ms) | $($row.p99_ms) | $($row.failed_rate) | $($row.success_rate) |"
    }
    $md += ""
    $md += "## Full Results"
    $md += ""
    $md += "| Operation | Status | req/s | p95(ms) | p99(ms) | Reason |"
    $md += "|---|---|---:|---:|---:|---|"
    foreach ($row in $resultRows) {
        $md += "| $($row.operation) | $($row.status) | $($row.req_rate) | $($row.p95_ms) | $($row.p99_ms) | $($row.reason) |"
    }
    Set-Content -Path $mdPath -Value ($md -join "`r`n") -Encoding UTF8

    Write-Host "[4/4] Done."
    Write-Host "CSV: $csvPath"
    Write-Host "MD : $mdPath"
} finally {
    Pop-Location
}
