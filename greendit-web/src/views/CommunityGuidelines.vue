<template>
  <div class="container max-w-4xl mx-auto px-3 sm:px-4 py-4 lg:py-8">
    <div class="mb-4 lg:mb-8">
      <h1 class="text-3xl font-bold mb-2">社区准则</h1>
      <p class="text-sm lg:text-base text-muted-foreground">让我们一起创建一个友善、包容的社区环境</p>
    </div>

    <!-- Main Content -->
    <div class="max-w-4xl mx-auto">
      <Card>
        <CardContent>
          <div class="prose prose-gray max-w-none">
            <section id="principles" class="mb-6 lg:mb-8">
              <h2 class="text-lg lg:text-xl font-semibold mb-3 lg:mb-4 flex items-center gap-2">
                <Heart class="h-5 w-5 text-green-600" />
                核心原则
                <Tooltip>
                  <TooltipTrigger>
                    <Info class="h-4 w-4 text-muted-foreground hover:text-foreground cursor-help" />
                  </TooltipTrigger>
                  <TooltipContent>
                    <p class="text-sm">这些是Greendit社区的基本价值观和行为准则</p>
                  </TooltipContent>
                </Tooltip>
              </h2>
              <div class="grid sm:grid-cols-2 gap-4">
                <div class="p-4 bg-green-50 dark:bg-green-950/30 rounded-lg">
                  <h3 class="font-medium mb-2 flex items-center gap-2">
                    <Users class="h-4 w-4" />
                    尊重他人
                    <Tooltip>
                      <TooltipTrigger>
                        <Info class="h-3 w-3 text-muted-foreground hover:text-foreground cursor-help" />
                      </TooltipTrigger>
                      <TooltipContent>
                        <p class="text-xs">包括但不限于：不人身攻击、不歧视、平等对待每个人</p>
                      </TooltipContent>
                    </Tooltip>
                  </h3>
                  <p class="text-sm text-muted-foreground">
                    尊重每个人的观点和经历，以礼待人，构建和谐社区。
                  </p>
                </div>
                <div class="p-4 bg-blue-50 dark:bg-blue-950/30 rounded-lg">
                  <h3 class="font-medium mb-2 flex items-center gap-2">
                    <Lightbulb class="h-4 w-4" />
                    分享价值
                  </h3>
                  <p class="text-sm text-muted-foreground">
                    分享有意义的内容，为社区贡献价值和见解。
                  </p>
                </div>
                <div class="p-4 bg-purple-50 dark:bg-purple-950/30 rounded-lg">
                  <h3 class="font-medium mb-2 flex items-center gap-2">
                    <Shield class="h-4 w-4" />
                    保持真实
                  </h3>
                  <p class="text-sm text-muted-foreground">
                    诚实发言，避免误导信息，做真实的自己。
                  </p>
                </div>
                <div class="p-4 bg-orange-50 dark:bg-orange-950/30 rounded-lg">
                  <h3 class="font-medium mb-2 flex items-center gap-2">
                    <Handshake class="h-4 w-4" />
                    建设性交流
                  </h3>
                  <p class="text-sm text-muted-foreground">
                    进行建设性对话，即使意见不同也要保持理性。
                  </p>
                </div>
              </div>
            </section>

            <Separator class="my-4 lg:my-6" />

            <section id="encouraged" class="mb-6 lg:mb-8">
              <h2 class="text-lg lg:text-xl font-semibold mb-3 lg:mb-4 flex items-center gap-2">
                <CheckCircle class="h-5 w-5 text-green-600" />
                鼓励的行为
              </h2>
              <div class="space-y-4">
                <div class="flex items-start gap-3">
                  <div
                    class="w-6 h-6 bg-green-100 dark:bg-green-900 rounded-full flex items-center justify-center mt-0.5">
                    <MessageCircle class="h-3 w-3 text-green-600" />
                  </div>
                  <div>
                    <h3 class="font-medium mb-1">参与有意义的讨论</h3>
                    <p class="text-sm text-muted-foreground">积极参与话题讨论，提供有价值的观点和见解</p>
                  </div>
                </div>

                <div class="flex items-start gap-3">
                  <div
                    class="w-6 h-6 bg-green-100 dark:bg-green-900 rounded-full flex items-center justify-center mt-0.5">
                    <Share2 class="h-3 w-3 text-green-600" />
                  </div>
                  <div>
                    <h3 class="font-medium mb-1">分享优质内容</h3>
                    <p class="text-sm text-muted-foreground">分享原创内容、有趣的发现或有用的资源</p>
                  </div>
                </div>

                <div class="flex items-start gap-3">
                  <div
                    class="w-6 h-6 bg-green-100 dark:bg-green-900 rounded-full flex items-center justify-center mt-0.5">
                    <HelpCircle class="h-3 w-3 text-green-600" />
                  </div>
                  <div>
                    <h3 class="font-medium mb-1">提供帮助和支持</h3>
                    <p class="text-sm text-muted-foreground">帮助新用户，回答问题，提供建设性反馈</p>
                  </div>
                </div>

                <div class="flex items-start gap-3">
                  <div
                    class="w-6 h-6 bg-green-100 dark:bg-green-900 rounded-full flex items-center justify-center mt-0.5">
                    <Flag class="h-3 w-3 text-green-600" />
                  </div>
                  <div>
                    <h3 class="font-medium mb-1">报告违规内容</h3>
                    <p class="text-sm text-muted-foreground">发现违规内容时，及时使用举报功能</p>
                  </div>
                </div>
              </div>
            </section>

            <Separator class="my-4 lg:my-6" />

            <section id="prohibited" class="mb-6 lg:mb-8">
              <h2 class="text-lg lg:text-xl font-semibold mb-3 lg:mb-4 flex items-center gap-2">
                <XCircle class="h-5 w-5 text-red-600" />
                禁止的行为
              </h2>
              <div class="space-y-4">
                <div class="p-4 rounded-lg bg-red-50/50 dark:bg-red-950/20">
                  <h3 class="font-medium mb-2 text-red-700 dark:text-red-400">骚扰和恶意行为</h3>
                  <ul class="list-disc list-inside space-y-1 text-sm text-muted-foreground">
                    <li>人身攻击、侮辱或威胁他人</li>
                    <li>恶意跟踪或骚扰其他用户</li>
                    <li>发布他人隐私信息</li>
                    <li>恶意刷屏或垃圾信息</li>
                  </ul>
                </div>

                <div class="p-4 rounded-lg bg-orange-50/50 dark:bg-orange-950/20">
                  <h3 class="font-medium mb-2 text-orange-700 dark:text-orange-400">虚假和误导信息</h3>
                  <ul class="list-disc list-inside space-y-1 text-sm text-muted-foreground">
                    <li>故意传播虚假信息或谣言</li>
                    <li>冒充他人或组织身份</li>
                    <li>发布误导性的标题或内容</li>
                    <li>恶意操控投票系统</li>
                  </ul>
                </div>

                <div class="p-4 rounded-lg bg-purple-50/50 dark:bg-purple-950/20">
                  <h3 class="font-medium mb-2 text-purple-700 dark:text-purple-400">违法和有害内容</h3>
                  <ul class="list-disc list-inside space-y-1 text-sm text-muted-foreground">
                    <li>违反法律法规的内容</li>
                    <li>暴力、仇恨或歧视性言论</li>
                    <li>未经授权的成人内容</li>
                    <li>涉及自伤或伤害他人的内容</li>
                  </ul>
                </div>

                <div class="p-4 rounded-lg bg-blue-50/50 dark:bg-blue-950/20">
                  <h3 class="font-medium mb-2 text-blue-700 dark:text-blue-400">商业和版权违规</h3>
                  <ul class="list-disc list-inside space-y-1 text-sm text-muted-foreground">
                    <li>未经许可的商业推广</li>
                    <li>侵犯版权的内容</li>
                    <li>恶意链接或钓鱼网站</li>
                    <li>传销或诈骗活动</li>
                  </ul>
                </div>
              </div>
            </section>

            <Separator class="my-4 lg:my-6" />

            <section id="violations" class="mb-6 lg:mb-8">
              <h2 class="text-lg lg:text-xl font-semibold mb-3 lg:mb-4 flex items-center gap-2">
                <AlertTriangle class="h-5 w-5 text-yellow-600" />
                违规处理流程
                <Tooltip>
                  <TooltipTrigger>
                    <Info class="h-4 w-4 text-muted-foreground hover:text-foreground cursor-help" />
                  </TooltipTrigger>
                  <TooltipContent>
                    <p class="text-sm">我们的审核流程公平、透明，保障所有用户的正当权益</p>
                  </TooltipContent>
                </Tooltip>
              </h2>
              <div class="space-y-4">
                <div class="grid sm:grid-cols-3 gap-4">
                  <div class="text-center p-4 bg-muted/30 rounded-lg">
                    <div
                      class="w-12 h-12 bg-yellow-100 dark:bg-yellow-900 rounded-full flex items-center justify-center mx-auto mb-2">
                      <Eye class="h-6 w-6 text-yellow-600" />
                    </div>
                    <h3 class="font-medium mb-1">发现违规</h3>
                    <p class="text-xs text-muted-foreground">用户举报或系统检测到违规行为</p>
                  </div>

                  <div class="text-center p-4 bg-muted/30 rounded-lg">
                    <div
                      class="w-12 h-12 bg-blue-100 dark:bg-blue-900 rounded-full flex items-center justify-center mx-auto mb-2">
                      <Search class="h-6 w-6 text-blue-600" />
                    </div>
                    <h3 class="font-medium mb-1">审核调查</h3>
                    <p class="text-xs text-muted-foreground">管理员审核内容并调查情况</p>
                  </div>

                  <div class="text-center p-4 bg-muted/30 rounded-lg">
                    <div
                      class="w-12 h-12 bg-green-100 dark:bg-green-900 rounded-full flex items-center justify-center mx-auto mb-2">
                      <Scale class="h-6 w-6 text-green-600" />
                    </div>
                    <h3 class="font-medium mb-1">处理决定</h3>
                    <p class="text-xs text-muted-foreground">根据情况采取相应的处理措施</p>
                  </div>
                </div>

                <div class="bg-muted/20 p-4 rounded-lg">
                  <h3 class="font-medium mb-3">可能的处理措施</h3>
                  <div class="grid sm:grid-cols-2 gap-3 text-sm">
                    <ul class="space-y-1">
                      <li class="flex items-center gap-2">
                        <Badge variant="secondary" class="text-xs">轻微</Badge>
                        内容删除 + 警告
                      </li>
                      <li class="flex items-center gap-2">
                        <Badge variant="secondary" class="text-xs">中等</Badge>
                        临时禁言 1-7 天
                      </li>
                    </ul>
                    <ul class="space-y-1">
                      <li class="flex items-center gap-2">
                        <Badge variant="destructive" class="text-xs">严重</Badge>
                        <Tooltip>
                          <TooltipTrigger>
                            <span class="cursor-help underline decoration-dotted">永久禁言或封号</span>
                          </TooltipTrigger>
                          <TooltipContent>
                            <p class="text-xs">适用于多次违规、恶意攻击或严重违反社区准则的用户</p>
                          </TooltipContent>
                        </Tooltip>
                      </li>
                      <li class="flex items-center gap-2">
                        <Badge variant="destructive" class="text-xs">违法</Badge>
                        上报相关部门
                      </li>
                    </ul>
                  </div>
                </div>
              </div>
            </section>

            <Separator class="my-4 lg:my-6" />

            <section id="appeals" class="mb-6 lg:mb-8">
              <h2 class="text-lg lg:text-xl font-semibold mb-3 lg:mb-4 flex items-center gap-2">
                <MessageSquare class="h-5 w-5 text-blue-600" />
                申诉和反馈
              </h2>
              <div class="space-y-4">
                <p class="text-sm text-muted-foreground">
                  如果您认为我们的处理决定有误，或者对社区准则有建议，欢迎联系我们：
                </p>

                <div class="grid sm:grid-cols-2 gap-4">
                  <div class="p-4 border rounded-lg">
                    <h3 class="font-medium mb-2 flex items-center gap-2">
                      <Mail class="h-4 w-4" />
                      申诉邮箱
                    </h3>
                    <p class="text-sm text-muted-foreground mb-2">appeal@greendit.com</p>
                    <p class="text-xs text-muted-foreground">处理时间：3-5个工作日</p>
                  </div>

                  <div class="p-4 border rounded-lg">
                    <h3 class="font-medium mb-2 flex items-center gap-2">
                      <MessageCircle class="h-4 w-4" />
                      社区反馈
                    </h3>
                    <p class="text-sm text-muted-foreground mb-2">feedback@greendit.com</p>
                    <p class="text-xs text-muted-foreground">欢迎提出改进建议</p>
                  </div>
                </div>
              </div>
            </section>

            <Separator class="my-4 lg:my-6" />

            <section class="mb-4">
              <div
                class="bg-linear-to-r from-green-50 to-blue-50 dark:from-green-950/30 dark:to-blue-950/30 p-6 rounded-lg text-center">
                <h3 class="font-semibold mb-2 flex items-center justify-center gap-2">
                  <Sparkles class="h-5 w-5 text-green-600" />
                  让我们共同建设美好社区
                  <Tooltip>
                    <TooltipTrigger>
                      <HelpCircle class="h-4 w-4 text-muted-foreground hover:text-foreground cursor-help" />
                    </TooltipTrigger>
                    <TooltipContent>
                      <div class="max-w-xs">
                        <p class="text-sm font-medium mb-1">需要帮助？</p>
                        <p class="text-xs">如有疑问，请联系管理员或查看帮助文档</p>
                      </div>
                    </TooltipContent>
                  </Tooltip>
                </h3>
                <p class="text-sm text-muted-foreground">
                  遵守准则不仅是规则，更是我们对彼此的承诺。让我们一起创造一个开放、友善、有价值的社区空间。
                </p>
              </div>
            </section>
          </div>
        </CardContent>
      </Card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Card, CardContent } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Separator } from '@/components/ui/separator'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import {
  Heart,
  Users,
  Lightbulb,
  Shield,
  Handshake,
  CheckCircle,
  MessageCircle,
  Share2,
  HelpCircle,
  Flag,
  XCircle,
  AlertTriangle,
  Eye,
  Search,
  Scale,
  MessageSquare,
  Mail,
  Sparkles,
  Info
} from 'lucide-vue-next'
</script>

<style scoped>
.prose {
  color: hsl(var(--foreground));
}

.prose h2 {
  color: hsl(var(--foreground));
  border-bottom: 1px solid hsl(var(--border));
  padding-bottom: 0.5rem;
}

.prose h3 {
  color: hsl(var(--foreground));
}

.prose p {
  margin-bottom: 1rem;
  line-height: 1.6;
}

.prose ul li {
  color: hsl(var(--muted-foreground));
  margin-bottom: 0.25rem;
}

@media (max-width: 768px) {
  .prose {
    font-size: 14px;
  }

  .prose h2 {
    font-size: 18px;
    margin-bottom: 0.75rem;
  }

  .prose h3 {
    font-size: 15px;
    margin-bottom: 0.5rem;
  }

  .prose p {
    margin-bottom: 0.75rem;
  }

  .prose ul li {
    margin-bottom: 0.125rem;
  }

  .prose .space-y-4>*+* {
    margin-top: 0.75rem;
  }

  .prose .space-y-3>*+* {
    margin-top: 0.5rem;
  }

  .grid {
    grid-template-columns: 1fr;
    gap: 0.75rem;
  }
}

@media (max-width: 1023px) {
  .lg\\:col-span-1 {
    display: none;
  }

  .lg\\:col-span-3 {
    grid-column: span 1;
  }
}
</style>