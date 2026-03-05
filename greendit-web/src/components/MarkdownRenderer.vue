<template>
  <div ref="contentRef" v-html="renderedContent" :class="['markdown-content', className]" @click="handleCopy" />
</template>

<script setup lang="ts">
import { computed } from "vue";
import { renderMarkdown } from "@/lib/markdown";
import { toast } from "vue-sonner";

interface Props {
  content: string;
  className?: string;
}

const props = withDefaults(defineProps<Props>(), {
  className: "",
});

const renderedContent = computed(() => {
  // Optimization: Removed verbose debug logging for performance
  return renderMarkdown(props.content);
});

// Handle copy button clicks via event delegation
const handleCopy = async (event: MouseEvent) => {
  const target = (event.target as HTMLElement).closest(
    ".copy-code-btn",
  ) as HTMLElement;
  if (!target) return;

  const wrapper = target.closest(".code-block-wrapper");
  if (!wrapper) return;

  const codeBlock = wrapper.querySelector("code");
  if (!codeBlock) return;

  const code = codeBlock.textContent || "";

  // Check if already in copied state to prevent race conditions
  if (target.dataset.copied === "true") return;

  try {
    await navigator.clipboard.writeText(code);

    // Visual feedback
    target.innerHTML = `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="lucide lucide-check pointer-events-none text-green-500"><path d="M20 6 9 17l-5-5"/></svg>`;
    target.dataset.copied = "true";

    setTimeout(() => {
      target.innerHTML = `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="lucide lucide-copy pointer-events-none"><rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/></svg>`;
      target.dataset.copied = "false";
    }, 2000);

    toast.success("代码已复制");
  } catch (err) {
    console.error("Failed to copy code:", err);
    toast.error("复制失败");
  }
};
</script>

<style scoped>
.markdown-content {
  line-height: 1.6;
}

/* 标题样式 */
.markdown-content :deep(h1),
.markdown-content :deep(h2),
.markdown-content :deep(h3),
.markdown-content :deep(h4) {
  color: var(--foreground);
}

.markdown-content :deep(h1) {
  font-size: 1.5rem;
  font-weight: 700;
  margin-bottom: 1rem;
  margin-top: 1.5rem;
}

.markdown-content :deep(h1:first-child) {
  margin-top: 0;
}

.markdown-content :deep(h2) {
  font-size: 1.25rem;
  font-weight: 700;
  margin-bottom: 0.75rem;
  margin-top: 1.25rem;
}

.markdown-content :deep(h2:first-child) {
  margin-top: 0;
}

.markdown-content :deep(h3) {
  font-size: 1.125rem;
  font-weight: 600;
  margin-bottom: 0.5rem;
  margin-top: 1rem;
}

.markdown-content :deep(h3:first-child) {
  margin-top: 0;
}

.markdown-content :deep(h4) {
  font-size: 1rem;
  font-weight: 600;
  margin-bottom: 0.5rem;
  margin-top: 0.75rem;
}

.markdown-content :deep(h4:first-child) {
  margin-top: 0;
}

/* 段落样式 */
.markdown-content :deep(p) {
  margin-bottom: 0.75rem;
  color: color-mix(in srgb, var(--foreground) 85%, transparent);
}

/* 列表样式 */
.markdown-content :deep(ul),
.markdown-content :deep(ol) {
  margin-bottom: 0.75rem;
  padding-left: 1.5rem;
}

.markdown-content :deep(ul li),
.markdown-content :deep(ol li) {
  color: color-mix(in srgb, var(--foreground) 85%, transparent);
  margin-bottom: 0.25rem;
}

.markdown-content :deep(ul li) {
  list-style-type: disc;
}

.markdown-content :deep(ol li) {
  list-style-type: decimal;
}

.markdown-content :deep(ul li::marker),
.markdown-content :deep(ol li::marker) {
  color: var(--muted-foreground);
}

.markdown-content :deep(ol li::marker) {
  font-weight: 500;
}

/* 链接样式 - 使用绿色品牌色 */
.markdown-content :deep(a) {
  color: var(--primary);
  text-decoration: underline;
}

.markdown-content :deep(a:hover) {
  color: color-mix(in srgb, var(--primary) 80%, black);
}

.dark .markdown-content :deep(a) {
  color: var(--primary);
}

.dark .markdown-content :deep(a:hover) {
  color: color-mix(in srgb, var(--primary) 85%, white);
}

/* 代码样式 */
.markdown-content :deep(code:not(pre code)) {
  background-color: var(--muted);
  color: var(--foreground);
  padding: 0.125rem 0.25rem;
  border-radius: var(--radius-sm);
  font-size: 0.875rem;
  font-family:
    ui-monospace, SFMono-Regular, "SF Mono", Consolas, "Liberation Mono", Menlo,
    monospace;
}

.markdown-content :deep(pre) {
  margin-bottom: 1rem;
  overflow: visible;
}

.markdown-content :deep(pre code) {
  /* 让highlight.js样式完全控制代码块样式 */
  display: block;
  line-height: 1.5;
  white-space: pre;
  overflow-wrap: normal;
  word-break: normal;
}

/* 确保代码块内的span元素正常显示 */
.markdown-content :deep(pre code span) {
  line-height: inherit;
}

/* 引用样式 */
.markdown-content :deep(blockquote) {
  border-left: 4px solid var(--primary);
  padding-left: 1rem;
  padding-top: 0.25rem;
  padding-bottom: 0.25rem;
  margin-bottom: 1rem;
  color: var(--muted-foreground);
  background-color: color-mix(in srgb, var(--accent) 50%, transparent);
  border-radius: 0 var(--radius-sm) var(--radius-sm) 0;
}

.dark .markdown-content :deep(blockquote) {
  border-left-color: var(--primary);
  background-color: color-mix(in srgb, var(--primary) 10%, transparent);
}

.markdown-content :deep(blockquote p) {
  color: var(--muted-foreground);
}

/* 表格样式 */
.markdown-content :deep(table) {
  width: 100%;
  margin-bottom: 1rem;
  border-collapse: separate;
  border-spacing: 0;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  overflow: hidden;
}

.markdown-content :deep(th) {
  background-color: var(--muted);
  border-bottom: 1px solid var(--border);
  padding: 0.75rem;
  text-align: left;
  font-weight: 600;
  color: var(--foreground);
}

.markdown-content :deep(th:not(:last-child)) {
  border-right: 1px solid var(--border);
}

.markdown-content :deep(td) {
  border-bottom: 1px solid var(--border);
  padding: 0.75rem;
  color: color-mix(in srgb, var(--foreground) 85%, transparent);
}

.markdown-content :deep(td:not(:last-child)) {
  border-right: 1px solid var(--border);
}

.markdown-content :deep(tr:last-child td) {
  border-bottom: none;
}

/* 分割线样式 */
.markdown-content :deep(hr) {
  border: 0;
  border-top: 1px solid var(--border);
  margin: 1.5rem 0;
}

/* 强调样式 */
.markdown-content :deep(strong) {
  font-weight: 700;
  color: var(--foreground);
}

.markdown-content :deep(em) {
  font-style: italic;
}

/* 图片样式 */
.markdown-content :deep(img) {
  max-width: 100%;
  height: auto;
  border-radius: var(--radius);
}
</style>
