<template>
  <Card ref="cardRef" class="hover:border-green-200 dark:hover:border-green-700 transition-colors py-2 px-3">
    <CardContent class="py-2 px-0">
      <div class="flex items-center justify-between mb-2">
        <div class="flex items-center space-x-2 text-xs text-muted-foreground min-w-0 flex-1">
          <router-link v-if="post.community" :to="`/g/${post.community.name}`"
            class="font-medium text-primary hover:text-green-700 dark:hover:text-green-300">
            g/{{ post.community.name }}
          </router-link>
          <span v-if="post.community">•</span>
          <router-link v-if="post.user" :to="`/user/${post.user.username}`"
            class="text-foreground hover:text-primary truncate">
            u/{{ post.user.username }}
          </router-link>
          <TimeDisplay :date="post.created_at" />
        </div>

        <div class="flex items-center space-x-1 shrink-0">
          <!-- 浏览量显示 -->
          <Tooltip v-if="viewCount !== undefined">
            <TooltipTrigger as-child>
              <div
                class="flex items-center space-x-1 text-xs text-muted-foreground cursor-help focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 rounded-sm"
                tabindex="0" :aria-label="`${viewCount} 次浏览`" @click.stop>
                <Eye class="w-3.5 h-3.5" />
                <span>{{ formatViewCount(viewCount) }}</span>
              </div>
            </TooltipTrigger>
            <TooltipContent>
              <p>{{ viewCount }} 次浏览</p>
            </TooltipContent>
          </Tooltip>

          <Tooltip v-if="isPinned">
            <TooltipTrigger as-child>
              <Button variant="ghost" size="sm" class="h-auto p-1 text-primary">
                <Pin class="w-3.5 h-3.5" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>
              <p>置顶帖子</p>
            </TooltipContent>
          </Tooltip>
        </div>
      </div>

      <div @click="handleCardClick" class="block group relative z-10 cursor-pointer">
        <h2
          class="text-base sm:text-lg font-semibold text-foreground group-hover:text-green-600 dark:group-hover:text-green-400 transition-colors mb-1 leading-tight">
          <router-link :to="`/post/${post.id}`" class="focus-visible:underline">
            {{ post.title }}
          </router-link>
        </h2>

        <!-- 渲染内容块 -->
        <div v-if="post.contentBlocks && post.contentBlocks.length > 0" class="text-sm mb-2">
          <div :id="contentId" :class="[
            showFullContent ? '' : 'line-clamp-wrapper',
            !showFullContent && isContentOverflowing ? 'has-overflow' : '',
          ]">
            <div v-for="block in displayedBlocks" :key="block.id || block.order" class="mb-2 last:mb-0">
              <!-- 文本块 -->
              <div v-if="block.type === 'text' && block.content" class="prose prose-sm max-w-none dark:prose-invert">
                <MarkdownRenderer :content="block.content" />
              </div>

              <!-- 图片块 -->
              <div v-else-if="block.type === 'image' && block.url" class="overflow-hidden rounded-lg">
                <img :src="block.url" :alt="block.title || post.title" :class="[
                  'w-full object-cover',
                  showFullContent ? '' : 'max-h-64',
                ]" loading="lazy" />
                <p v-if="block.title" class="text-xs text-gray-600 dark:text-gray-400 mt-1">
                  {{ block.title }}
                </p>
              </div>

              <!-- 视频块 -->
              <div v-else-if="block.type === 'video' && block.url" class="overflow-hidden rounded-lg">
                <video :src="block.url" controls :class="['w-full', showFullContent ? '' : 'max-h-64']"
                  preload="metadata">
                  您的浏览器不支持视频播放。
                </video>
                <p v-if="block.title" class="text-xs text-gray-600 dark:text-gray-400 mt-1">
                  {{ block.title }}
                </p>
              </div>

              <!-- 链接块 -->
              <div v-else-if="block.type === 'link' && block.url" class="border rounded-lg p-3 bg-muted">
                <a :href="block.url" target="_blank" rel="noopener noreferrer"
                  class="text-blue-600 dark:text-blue-400 hover:underline block">
                  <div class="flex items-start space-x-2">
                    <div class="flex-1 min-w-0">
                      <p v-if="block.title" class="font-medium text-sm">
                        {{ block.title }}
                      </p>
                      <p class="text-xs text-muted-foreground truncate">
                        {{ block.url }}
                      </p>
                      <p v-if="block.content" class="text-xs text-muted-foreground mt-1">
                        {{ block.content }}
                      </p>
                    </div>
                  </div>
                </a>
              </div>

              <!-- 投票块 -->
              <div v-else-if="block.type === 'poll'" class="border rounded-lg p-3 bg-muted">
                <p v-if="block.title" class="font-medium text-sm mb-2">
                  {{ block.title }}
                </p>
                <p v-if="block.content" class="text-xs text-muted-foreground">
                  {{ block.content }}
                </p>
                <div class="text-xs text-muted-foreground mt-1">
                  投票功能即将上线
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 展开/收起按钮 -->
        <div v-if="shouldShowExpandButton" class="mb-2">
          <Button variant="ghost" size="sm" @click.stop="toggleContent" :aria-expanded="showFullContent"
            :aria-controls="contentId" :aria-label="showFullContent ? '收起内容' : '展开更多内容'"
            class="flex items-center gap-1 text-primary hover:text-green-700 dark:hover:text-green-300 p-0 h-auto font-medium text-xs transition-colors duration-200">
            <span>{{ showFullContent ? "收起" : "展开" }}</span>
            <component :is="showFullContent ? ChevronUp : ChevronDown" class="w-3.5 h-3.5" aria-hidden="true" />
          </Button>
        </div>
      </div>

      <div class="flex items-center justify-between">
        <div class="flex items-center space-x-2">
          <div class="flex items-center bg-muted rounded-full">
            <Tooltip>
              <TooltipTrigger as-child>
                <Button @click="$emit('upvote', post.id)" variant="ghost" size="sm" aria-label="点赞"
                  :aria-pressed="post.user_vote === 1" :class="[
                    'p-1 rounded-l-full transition-colors h-auto',
                    post.user_vote === 1
                      ? 'text-orange-500 bg-orange-50'
                      : 'text-gray-500 hover:text-orange-500 hover:bg-orange-50',
                  ]">
                  <ArrowUp class="w-3.5 h-3.5" />
                </Button>
              </TooltipTrigger>
              <TooltipContent>
                <p>点赞</p>
              </TooltipContent>
            </Tooltip>

            <span :class="[
              'px-1.5 text-xs font-medium min-w-6 text-center',
              post.user_vote === 1
                ? 'text-orange-500'
                : post.user_vote === -1
                  ? 'text-blue-500'
                  : 'text-foreground',
            ]" :aria-label="`当前票数: ${post.vote_count}`">
              {{ formatVotes(post.vote_count) }}
            </span>

            <Tooltip>
              <TooltipTrigger as-child>
                <Button @click="$emit('downvote', post.id)" variant="ghost" size="sm" aria-label="点踩"
                  :aria-pressed="post.user_vote === -1" :class="[
                    'p-1 rounded-r-full transition-colors h-auto',
                    post.user_vote === -1
                      ? 'text-blue-500 bg-blue-50'
                      : 'text-gray-500 hover:text-blue-500 hover:bg-blue-50',
                  ]">
                  <ArrowDown class="w-3.5 h-3.5" />
                </Button>
              </TooltipTrigger>
              <TooltipContent>
                <p>点踩</p>
              </TooltipContent>
            </Tooltip>
          </div>

          <Button variant="ghost" size="sm" as-child class="h-auto p-1">
            <router-link :to="`/post/${post.id}#comments`" :aria-label="`${post.comment_count} 条评论`"
              class="flex items-center space-x-1 text-muted-foreground hover:text-primary">
              <MessageCircle class="w-3.5 h-3.5" aria-hidden="true" />
              <span class="text-xs">{{ post.comment_count }}</span>
            </router-link>
          </Button>

          <Tooltip>
            <TooltipTrigger as-child>
              <Button @click="sharePost" variant="ghost" size="sm" :aria-label="isCopied ? '已复制' : '分享'"
                class="h-auto p-1 text-muted-foreground hover:text-primary">
                <Check v-if="isCopied" class="w-3.5 h-3.5 text-primary" />
                <Share v-else class="w-3.5 h-3.5" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>
              <p>{{ isCopied ? "已复制!" : "分享" }}</p>
            </TooltipContent>
          </Tooltip>

          <Tooltip>
            <TooltipTrigger as-child>
              <Button @click="$emit('save', post.id)" variant="ghost" size="sm"
                :aria-label="post.is_saved ? '取消收藏' : '收藏'" :class="[
                  'h-auto p-1 transition-colors',
                  post.is_saved
                    ? 'text-yellow-600 dark:text-yellow-400 hover:text-yellow-700 dark:hover:text-yellow-300'
                    : 'text-muted-foreground hover:text-yellow-600 dark:hover:text-yellow-400',
                ]">
                <Bookmark class="w-3.5 h-3.5" :fill="post.is_saved ? 'currentColor' : 'none'" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>
              <p>{{ post.is_saved ? "取消收藏" : "收藏" }}</p>
            </TooltipContent>
          </Tooltip>
        </div>

        <div class="flex items-center space-x-2">
          <!-- 标签显示 -->
          <div v-if="post.tags && post.tags.length > 0" class="flex items-center flex-wrap gap-1">
            <Badge v-for="tag in post.tags" :key="typeof tag === 'object' ? tag.id : tag" variant="secondary" as-child
              class="bg-green-100 dark:bg-green-900/20 text-green-800 dark:text-green-300 hover:bg-green-200 dark:hover:bg-green-800/30 border-0 dark:border dark:border-green-700/50 text-xs px-1.5 py-0.5">
              <router-link :to="getTagLink(tag)" @click.stop
                class="inline-block focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 rounded-full outline-none">
                {{ typeof tag === "object" ? tag.name : tag }}
              </router-link>
            </Badge>
          </div>

          <!-- 更多操作菜单 - 仅创建者可见 -->
          <DropdownMenu v-if="isAuthor">
            <DropdownMenuTrigger as-child>
              <Button variant="ghost" size="sm" aria-label="更多操作"
                class="h-auto p-1 text-muted-foreground hover:text-gray-600 dark:hover:text-gray-300">
                <MoreHorizontal class="w-3.5 h-3.5" />
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem @click.stop="showDeleteDialog"
                class="text-red-600 dark:text-red-400 focus:text-red-600 dark:focus:text-red-400">
                <Trash2 class="w-4 h-4 mr-2" />
                删除帖子
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>
    </CardContent>
  </Card>

  <!-- 删除确认对话框 -->
  <ConfirmDialog v-model:isOpen="isDeleteDialogOpen" title="删除帖子" :description="`确定要删除帖子「${post.title}」吗？删除后无法恢复。`"
    :isLoading="isDeleting" @confirm="handleDeletePost" />
</template>

<script setup lang="ts">
import { ref, computed } from "vue";
import {
  ArrowUp,
  ArrowDown,
  MessageCircle,
  Share,
  Bookmark,
  Pin,
  Eye,
  Trash2,
  MoreHorizontal,
  Check,
  ChevronDown,
  ChevronUp,
} from "lucide-vue-next";
import { Card, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import MarkdownRenderer from "@/components/MarkdownRenderer.vue";
import ConfirmDialog from "@/components/ConfirmDialog.vue";
import TimeDisplay from "@/components/TimeDisplay.vue";
import { formatVotes, formatViewCount } from "@/lib/utils";
import type { Post } from "@/types/entities";
import { toast } from "vue-sonner";
import { useAuthStore } from "@/stores/auth";
import { useRouter } from "vue-router";

const emit = defineEmits<{
  upvote: [postId: number];
  downvote: [postId: number];
  save: [postId: number];
  deleted: [postId: number];
  delete: [postId: number];
}>();

interface Props {
  post: Post;
}

const props = defineProps<Props>();
const authStore = useAuthStore();
const router = useRouter();

// 删除相关状态
const isDeleteDialogOpen = ref(false);
const isDeleting = ref(false);
const isCopied = ref(false);

const getTagLink = (tag: string | { id: number; name: string }) => {
  if (typeof tag === "object") {
    return `/tags/${tag.id}`;
  }
  return `/search?q=${encodeURIComponent(tag)}`;
};

// 计算属性
const viewCount = computed(() => props.post.view_count);
const isPinned = computed(() => props.post.is_pinned);

// 生成内容的唯一ID
const contentId = computed(() => `post-content-${props.post.id}`);

// 检查当前用户是否是帖子作者
const isAuthor = computed(() => {
  return (
    authStore.user &&
    props.post.user &&
    authStore.user.id === props.post.user.id
  );
});

// 展开/收起状态
const showFullContent = ref(false);

// ⚡ Performance Optimization:
// Compute displayed blocks to avoid rendering heavy Markdown components for hidden content.
// When collapsed, only render the first 3 blocks (enough to fill the 4.5rem height).
const displayedBlocks = computed(() => {
  if (showFullContent.value) {
    return props.post.contentBlocks;
  }
  // Safe default: return first 3 blocks for preview
  return props.post.contentBlocks?.slice(0, 3) || [];
});

// 判断是否需要显示展开按钮
const shouldShowExpandButton = computed(() => {
  // 如果有contentBlocks，检查所有文本块的总长度
  if (props.post.contentBlocks && props.post.contentBlocks.length > 0) {
    // If we have many blocks, we definitely need expand button
    if (props.post.contentBlocks.length > 3) return true;

    let totalLength = 0;
    let totalLines = 0;

    // Optimization: Single pass loop to avoid multiple iterations and string allocations
    for (const block of props.post.contentBlocks) {
      // Check for any non-text blocks (images, videos, etc) - they likely need more space than 4.5rem
      if (block.type !== "text") return true;

      if (block.content) {
        totalLength += block.content.length;
        // Optimization: Early exit if length limit exceeded
        if (totalLength > 300) return true;

        // Count lines efficiently without splitting string
        let lines = 1;
        for (let i = 0; i < block.content.length; i++) {
          if (block.content[i] === "\n") {
            lines++;
          }
        }
        totalLines += lines;
        // Optimization: Early exit if line limit exceeded
        if (totalLines > 3) return true;
      }
    }
  }

  return false;
});

// ⚡ Performance Optimization:
// Use computed property instead of DOM measurement to avoid forced reflows.
// We assume if we show the expand button, the content is overflowing (or potentially overflowing).
const isContentOverflowing = computed(() => shouldShowExpandButton.value);

const toggleContent = () => {
  showFullContent.value = !showFullContent.value;
};

const sharePost = async () => {
  const url = `${window.location.origin}/post/${props.post.id}`;

  // 获取分享文本
  let shareText = "";
  if (props.post.contentBlocks && props.post.contentBlocks.length > 0) {
    // 从contentBlocks中提取文本内容
    const textBlocks = props.post.contentBlocks.filter(
      (block) => block.type === "text" && block.content,
    );
    if (textBlocks.length > 0) {
      shareText = textBlocks
        .map((block) => block.content)
        .join(" ")
        .substring(0, 100);
      if (shareText.length === 100) shareText += "...";
    }
  }

  // 优先使用浏览器原生分享 API
  if (navigator.share) {
    try {
      await navigator.share({
        title: props.post.title,
        text: shareText,
        url: url,
      });
      return;
    } catch (err: unknown) {
      // 如果是用户取消分享，不做任何操作
      if (err instanceof Error && err.name === "AbortError") {
        return;
      }
      // 其他错误则继续执行降级处理
      // Web Share API 失败，降级到剪贴板
    }
  }

  // 降级处理：复制到剪贴板
  try {
    await navigator.clipboard.writeText(url);
    isCopied.value = true;
    setTimeout(() => {
      isCopied.value = false;
    }, 2000);
    toast.success("链接已复制到剪贴板");
  } catch (err: unknown) {
    console.error("复制失败:", err);
    // 最后的降级：提示用户手动复制
    prompt("复制失败，请手动复制链接：", url);
  }
};

// 显示删除对话框
const showDeleteDialog = () => {
  isDeleteDialogOpen.value = true;
};

// 处理删除帖子 - 通过 emit 交由父组件处理
const handleDeletePost = () => {
  emit("delete", props.post.id);
  isDeleteDialogOpen.value = false;
};

// 处理卡片点击导航
const handleCardClick = (e: MouseEvent) => {
  // 如果有文本被选中，不进行导航
  const selection = window.getSelection();
  if (selection && selection.toString().length > 0) return;

  const target = e.target as HTMLElement;
  // 如果点击的是交互式元素（链接、按钮、输入框等），不进行导航
  // 注意：标题现在是一个 router-link，所以它也会被这里捕获，由浏览器默认处理
  if (target.closest('a, button, input, textarea, video, [role="button"]'))
    return;

  router.push(`/post/${props.post.id}`);
};
</script>

<style scoped>
.line-clamp-wrapper {
  overflow: hidden;
  position: relative;
  max-height: 4.5rem;
}

.line-clamp-wrapper.has-overflow::after {
  content: "";
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  height: 1.5rem;
  background: linear-gradient(to bottom, transparent, var(--card));
}

/* 在截断模式下，减少Markdown元素的间距 */
.line-clamp-wrapper :deep(h1),
.line-clamp-wrapper :deep(h2),
.line-clamp-wrapper :deep(h3),
.line-clamp-wrapper :deep(h4) {
  margin-top: 0.25rem;
  margin-bottom: 0.125rem;
}

.line-clamp-wrapper :deep(h1:first-child),
.line-clamp-wrapper :deep(h2:first-child),
.line-clamp-wrapper :deep(h3:first-child),
.line-clamp-wrapper :deep(h4:first-child) {
  margin-top: 0;
}

.line-clamp-wrapper :deep(p) {
  margin-bottom: 0.25rem;
}

.line-clamp-wrapper :deep(ul),
.line-clamp-wrapper :deep(ol) {
  margin-bottom: 0.25rem;
}

.line-clamp-wrapper :deep(pre) {
  max-height: 3rem;
  overflow: hidden;
  margin-bottom: 0.25rem;
  line-height: 1.4;
}

.line-clamp-wrapper :deep(pre code) {
  line-height: 1.4;
  white-space: pre;
  overflow-wrap: normal;
}

.line-clamp-wrapper :deep(pre code span) {
  line-height: inherit;
}

.line-clamp-wrapper :deep(blockquote) {
  margin-bottom: 0.25rem;
}

@media (max-width: 640px) {
  .line-clamp-wrapper {
    max-height: 3.5rem;
  }
}
</style>
