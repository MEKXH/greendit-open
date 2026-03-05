<template>
  <div class="space-y-4">
    <div v-for="(block, blockIndex) in contentBlocks" :key="block.id || block.order" class="content-block">
      <!-- Text Block -->
      <div v-if="block.type === 'text'" class="prose prose-sm dark:prose-invert max-w-none">
        <MarkdownRenderer :content="block.content || ''" />
      </div>

      <!-- Image Block -->
      <div v-else-if="block.type === 'image'" class="space-y-2">
        <a v-if="block.url" :href="block.url" target="_blank" rel="noopener noreferrer"
          class="block cursor-zoom-in rounded-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-green-500"
          :aria-label="block.title ? `查看大图: ${block.title}` : '查看大图'">
          <img :src="block.url" :alt="block.title || '图片内容'"
            class="max-w-full h-auto rounded-lg shadow-sm hover:opacity-95 transition-opacity" />
        </a>
        <img v-else :src="block.url" :alt="block.title || '图片内容'" class="max-w-full h-auto rounded-lg shadow-sm" />
        <p v-if="block.title" class="text-sm text-muted-foreground text-center">
          {{ block.title }}
        </p>
        <p v-if="block.metadata?.filename" class="text-xs text-muted-foreground text-center">
          文件名: {{ block.metadata.filename }}
        </p>
      </div>

      <!-- Video Block -->
      <div v-else-if="block.type === 'video'" class="space-y-2">
        <div class="aspect-video bg-muted rounded-lg overflow-hidden">
          <iframe v-if="getEmbedUrl(block.url || '')" :src="getEmbedUrl(block.url || '')" :title="block.title || '视频内容'"
            class="w-full h-full" frameborder="0" allowfullscreen></iframe>
          <div v-else class="w-full h-full flex items-center justify-center">
            <div class="text-center">
              <Video class="mx-auto h-12 w-12 text-muted-foreground mb-2" />
              <p class="text-sm text-muted-foreground">不支持的视频格式</p>
              <a :href="block.url || ''" target="_blank" class="text-green-600 hover:text-green-800 text-sm underline">
                在新窗口中打开视频
              </a>
            </div>
          </div>
        </div>
        <p v-if="block.title" class="text-sm text-muted-foreground text-center">
          {{ block.title }}
        </p>
      </div>

      <!-- Link Block -->
      <div v-else-if="block.type === 'link'" class="space-y-2">
        <a :href="block.url" target="_blank" rel="noopener noreferrer"
          class="block p-4 border border-border rounded-lg hover:bg-accent transition-colors"
          :aria-label="`${block.title || block.url} (opens in a new tab)`">
          <div class="flex items-start gap-3">
            <div class="shrink-0">
              <ExternalLink class="w-5 h-5 text-muted-foreground mt-0.5" />
            </div>
            <div class="flex-1 min-w-0">
              <h3 v-if="block.title" class="font-medium text-foreground mb-1 truncate">
                {{ block.title }}
              </h3>
              <p class="text-sm text-muted-foreground truncate">
                {{ block.url }}
              </p>
            </div>
          </div>
        </a>
      </div>

      <!-- Code Block -->
      <div v-else-if="block.type === 'code'" class="relative group">
        <div v-if="block.metadata?.language"
          class="absolute top-0 left-0 px-3 py-1 text-xs text-muted-foreground bg-muted rounded-tl-lg rounded-br-lg select-none">
          {{ block.metadata.language }}
        </div>
        <button
          class="absolute top-2 right-2 px-2 py-1 text-xs text-muted-foreground bg-muted hover:bg-accent rounded opacity-0 group-hover:opacity-100 transition-opacity focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 outline-none"
          @click="copyCode(block.content || '')">
          复制
        </button>
        <pre class="bg-secondary text-secondary-foreground rounded-lg p-4 overflow-x-auto text-sm font-mono"
          :class="{ 'pt-8': block.metadata?.language }"><code>{{ block.content }}</code></pre>
      </div>

      <!-- Quote Block -->
      <div v-else-if="block.type === 'quote'"
        class="border-l-4 border-green-500 pl-4 py-2 italic text-muted-foreground bg-muted/30 rounded-r-lg">
        <p>{{ block.content }}</p>
        <p v-if="block.metadata?.attribution" class="text-sm mt-2 not-italic font-medium">
          — {{ block.metadata.attribution }}
        </p>
      </div>

      <!-- Poll Block -->
      <div v-else-if="block.type === 'poll'" class="space-y-3">
        <div class="p-4 border border-border rounded-lg bg-muted/50" role="radiogroup"
          :aria-labelledby="`poll-question-${props.postId || 'preview'}-${block.id || blockIndex}`">
          <h3 :id="`poll-question-${props.postId || 'preview'}-${block.id || blockIndex}`"
            class="font-medium text-foreground mb-3">
            {{ block.content }}
          </h3>
          <div class="space-y-2">
            <div v-for="(option, index) in pollOptions" :key="option.id ?? index"
              class="flex items-center gap-2 relative">
              <div class="flex-1 relative">
                <input type="radio" :id="`poll-${props.postId || 'preview'}-${block.id || blockIndex}-option-${index}`"
                  :name="`poll-${props.postId || 'preview'}-${block.id || blockIndex}`" :value="option.id ?? index"
                  :disabled="!canVote ||
                    (userVotedOptionId !== null &&
                      userVotedOptionId !== (option.id ?? index))
                    " :checked="userVotedOptionId === (option.id ?? index)" @change="handleVote(option.id ?? index)"
                  @click.stop class="peer sr-only" />
                <label :for="`poll-${props.postId || 'preview'}-${block.id || blockIndex}-option-${index}`"
                  class="block w-full group transition-all duration-200" :class="[
                    !canVote ||
                      (userVotedOptionId !== null &&
                        userVotedOptionId !== (option.id ?? index))
                      ? 'cursor-not-allowed opacity-80'
                      : 'cursor-pointer',
                  ]" @click.stop>
                  <div
                    class="relative bg-background rounded-full h-8 overflow-hidden transition-all duration-300 peer-focus-visible:ring-2 peer-focus-visible:ring-primary peer-focus-visible:ring-offset-2">
                    <!-- 投票进度条 -->
                    <div class="absolute left-0 top-0 h-full transition-all duration-300" :class="[
                      userVotedOptionId === (option.id ?? index)
                        ? 'bg-primary/30'
                        : 'bg-primary/20 group-hover:bg-primary/25',
                    ]" :style="{ width: `${getPercentage(option.votes ?? 0)}%` }"></div>

                    <!-- 选项内容 -->
                    <div class="relative z-10 px-3 py-1.5 text-sm flex items-center justify-between">
                      <div class="flex items-center gap-2">
                        <!-- 选中标记 -->
                        <div v-if="userVotedOptionId === (option.id ?? index)"
                          class="w-4 h-4 rounded-full border-2 border-primary flex items-center justify-center">
                          <div class="w-2 h-2 rounded-full bg-primary"></div>
                        </div>
                        <div v-else
                          class="w-4 h-4 rounded-full border-2 border-muted-foreground/40 group-hover:border-primary/60">
                        </div>

                        <span class="truncate">{{ option.text }}</span>
                      </div>

                      <span class="text-muted-foreground shrink-0">
                        {{ option.votes ?? 0 }} 票
                      </span>
                    </div>
                  </div>
                </label>
              </div>
            </div>
          </div>

          <!-- 投票状态信息 -->
          <div class="flex items-center justify-between mt-3">
            <p class="text-xs text-muted-foreground">
              总计 {{ totalVotes }} 票
            </p>

            <div class="flex items-center gap-2">
              <span v-if="userVotedOptionId !== null" class="text-xs text-primary">
                ✓ 已投票
              </span>
              <span v-else-if="!canVote" class="text-xs text-muted-foreground">
                需要登录才能投票
              </span>
              <button v-if="userVotedOptionId !== null && !isVoting" type="button" @click="handleRemoveVote"
                class="text-xs px-2 py-1 h-auto text-muted-foreground hover:text-foreground underline">
                取消投票
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { Video, ExternalLink } from "lucide-vue-next";
import { toast } from "vue-sonner";
import { useAuthStore } from "@/stores/auth";
import MarkdownRenderer from "@/components/MarkdownRenderer.vue";
import type { ContentBlockDTO } from "@/types/api";

// 创建一个更灵活的内容块类型，允许id为可选
interface FlexibleContentBlock extends Omit<ContentBlockDTO, "id"> {
  id?: number;
}

interface Props {
  contentBlocks: FlexibleContentBlock[];
  postId?: number;
  userVote?: number | null;
}

const props = defineProps<Props>();

const emit = defineEmits(["vote", "removeVote"]);

const authStore = useAuthStore();
const isVoting = ref(false);

// 检查用户是否可以投票
const canVote = computed(() => {
  return authStore.isAuthenticated && props.postId !== undefined;
});

// 获取用户投票的选项ID (简化版本)
const userVotedOptionId = ref<string | number | null>(null);

// 提取投票选项
const pollOptions = computed(() => {
  const pollBlock = props.contentBlocks.find((block) => block.type === "poll");
  if (!pollBlock?.metadata?.options) return [];
  return pollBlock.metadata.options;
});

// 计算总票数
const totalVotes = computed(() => {
  return pollOptions.value.reduce(
    (total: number, option: any) => total + (option.votes || 0),
    0,
  );
});

// 获取投票百分比
const getPercentage = (votes: number) => {
  if (totalVotes.value === 0) return 0;
  return Math.round((votes / totalVotes.value) * 100);
};

// 处理投票
const handleVote = (optionId: string | number) => {
  if (!canVote.value) {
    toast.error("请先登录后再投票");
    return;
  }

  if (isVoting.value) return;

  // 更新本地投票状态
  userVotedOptionId.value = optionId;

  // 更新选项投票数 (临时方案)
  const pollBlock = props.contentBlocks.find((block) => block.type === "poll");
  if (pollBlock?.metadata?.options) {
    const option = pollBlock.metadata.options.find(
      (opt: any) => (opt.id ?? 0) === optionId,
    );
    if (option) {
      option.votes = (option.votes ?? 0) + 1;
    }
  }

  // 通知父组件
  emit("vote", optionId);
};

// 处理取消投票
const handleRemoveVote = () => {
  if (!canVote.value) return;

  if (isVoting.value || !userVotedOptionId.value) return;

  // 更新选项投票数 (临时方案)
  const pollBlock = props.contentBlocks.find((block) => block.type === "poll");
  if (pollBlock?.metadata?.options) {
    const option = pollBlock.metadata.options.find(
      (opt: any) => (opt.id ?? 0) === userVotedOptionId.value,
    );
    if (option) {
      option.votes = Math.max(0, (option.votes ?? 0) - 1);
    }
  }

  // 清除本地投票状态
  userVotedOptionId.value = null;

  // 通知父组件
  emit("removeVote");
};

// 获取视频嵌入URL
const getEmbedUrl = (url: string): string => {
  // YouTube
  const youtubeMatch = url.match(
    /(?:youtube\.com\/watch\?v=|youtu\.be\/)([^&\n?#]+)/,
  );
  if (youtubeMatch) {
    return `https://www.youtube.com/embed/${youtubeMatch[1]}`;
  }

  // Bilibili
  const bilibiliMatch = url.match(/bilibili\.com\/video\/([^&\n?#]+)/);
  if (bilibiliMatch) {
    return `https://player.bilibili.com/player.html?bvid=${bilibiliMatch[1]}`;
  }

  // 如果没有匹配的格式，返回空字符串
  return "";
};

// 复制代码到剪贴板
const copyCode = async (code: string) => {
  try {
    await navigator.clipboard.writeText(code);
    toast.success("代码已复制到剪贴板");
  } catch {
    toast.error("复制失败");
  }
};
</script>

<style scoped>
.prose {
  color: var(--foreground);
}

.prose p {
  margin: 0;
  line-height: 1.6;
}

.content-block {
  animation: fadeIn 0.3s ease-in-out;
}

@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(10px);
  }

  to {
    opacity: 1;
    transform: translateY(0);
  }
}
</style>
