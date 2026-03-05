<template>
  <div class="container max-w-4xl mx-auto px-3 sm:px-4 py-8">
    <div class="mb-8">
      <h1 class="text-3xl font-bold mb-2">服务条款</h1>
      <p class="text-muted-foreground">最后更新：{{ lastUpdated }}</p>
    </div>

    <Card class="mb-6">
      <CardContent>
        <div class="prose prose-gray max-w-none">
          <section class="mb-8">
            <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
              <FileText class="h-5 w-5" />
              1. 接受条款
            </h2>
            <p class="mb-4">
              欢迎使用 Greendit！通过访问和使用我们的服务，您同意遵守这些服务条款。如果您不同意这些条款，请不要使用我们的服务。
            </p>
            <p>
              我们可能会随时修改这些条款。重大变更将通过网站通知或电子邮件告知用户。继续使用服务即表示您接受修改后的条款。
            </p>
          </section>

          <Separator class="my-6" />

          <section class="mb-8">
            <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
              <Users class="h-5 w-5" />
              2. 用户账户
            </h2>
            <div class="space-y-4">
              <div>
                <h3 class="font-medium mb-2">账户注册</h3>
                <ul class="list-disc list-inside space-y-1 text-sm">
                  <li>您必须提供准确、完整的注册信息</li>
                  <li>您有责任保护账户密码的安全</li>
                  <li>一人只能注册一个主账户</li>
                  <li>禁止冒充他人或组织</li>
                </ul>
              </div>
              <div>
                <h3 class="font-medium mb-2">账户责任</h3>
                <ul class="list-disc list-inside space-y-1 text-sm">
                  <li>您对账户下的所有活动负责</li>
                  <li>如发现未经授权使用，请立即通知我们</li>
                  <li>我们有权暂停或终止违规账户</li>
                </ul>
              </div>
            </div>
          </section>

          <Separator class="my-6" />

          <section class="mb-8">
            <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
              <MessageSquare class="h-5 w-5" />
              3. 内容和行为规范
            </h2>
            <div class="space-y-4">
              <div>
                <h3 class="font-medium mb-2">允许的内容</h3>
                <ul class="list-disc list-inside space-y-1 text-sm">
                  <li>原创内容和合理的转载</li>
                  <li>建设性的讨论和交流</li>
                  <li>尊重他人观点的辩论</li>
                  <li>有价值的信息分享</li>
                </ul>
              </div>
              <div>
                <h3 class="font-medium mb-2">禁止的行为</h3>
                <ul class="list-disc list-inside space-y-1 text-sm">
                  <li>发布违法、有害或不当内容</li>
                  <li>骚扰、威胁或侮辱其他用户</li>
                  <li>发布虚假信息或恶意传播谣言</li>
                  <li>垃圾邮件、广告或恶意营销</li>
                  <li>侵犯他人知识产权</li>
                  <li>恶意刷票或操控社区</li>
                </ul>
              </div>
            </div>
          </section>

          <Separator class="my-6" />

          <section class="mb-8">
            <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
              <Shield class="h-5 w-5" />
              4. 隐私和数据保护
            </h2>
            <div class="space-y-3">
              <p class="text-sm">
                我们认真对待您的隐私。我们收集的信息仅用于提供更好的服务：
              </p>
              <ul class="list-disc list-inside space-y-1 text-sm">
                <li>账户信息（用户名、邮箱、密码哈希）</li>
                <li>发布的内容和互动记录</li>
                <li>使用统计和偏好设置</li>
                <li>必要的技术信息（IP地址、设备信息）</li>
              </ul>
              <p class="text-sm">
                我们不会出售您的个人信息，也不会与第三方分享，除非法律要求或获得您的明确同意。
              </p>
            </div>
          </section>

          <Separator class="my-6" />

          <section class="mb-8">
            <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
              <AlertTriangle class="h-5 w-5" />
              5. 服务可用性和责任限制
            </h2>
            <div class="space-y-3">
              <div>
                <h3 class="font-medium mb-2">服务可用性</h3>
                <ul class="list-disc list-inside space-y-1 text-sm">
                  <li>我们努力保持服务的稳定运行，但不保证100%可用</li>
                  <li>可能因维护、升级或不可抗力而暂时中断</li>
                  <li>我们会提前通知计划内的维护</li>
                </ul>
              </div>
              <div>
                <h3 class="font-medium mb-2">责任限制</h3>
                <ul class="list-disc list-inside space-y-1 text-sm">
                  <li>服务按"现状"提供，不提供任何明示或暗示的担保</li>
                  <li>我们不对用户生成的内容负责</li>
                  <li>不对因使用服务而产生的任何损失承担责任</li>
                  <li>在法律允许的范围内，总责任不超过100元人民币</li>
                </ul>
              </div>
            </div>
          </section>

          <Separator class="my-6" />

          <section class="mb-8">
            <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
              <Scale class="h-5 w-5" />
              6. 争议解决
            </h2>
            <div class="space-y-3">
              <p class="text-sm">
                如果您对我们的服务有任何争议或投诉：
              </p>
              <ul class="list-disc list-inside space-y-1 text-sm">
                <li>首先通过邮件联系我们：support@greendit.com</li>
                <li>我们会在7个工作日内回复并尝试解决</li>
                <li>如无法协商解决，可通过法律途径解决</li>
                <li>适用中华人民共和国法律</li>
              </ul>
            </div>
          </section>

          <Separator class="my-6" />

          <section class="mb-8">
            <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
              <Clock class="h-5 w-5" />
              7. 条款生效和联系方式
            </h2>
            <div class="space-y-3">
              <p class="text-sm">
                本服务条款自您开始使用服务时生效。如有任何问题，请联系我们：
              </p>
              <div class="bg-muted/50 p-4 rounded-lg">
                <ul class="space-y-2 text-sm">
                  <li class="flex items-center gap-2">
                    <Mail class="h-4 w-4" />
                    邮箱：support@greendit.com
                  </li>
                  <li class="flex items-center gap-2">
                    <MapPin class="h-4 w-4" />
                    地址：中国大陆
                  </li>
                  <li class="flex items-center gap-2">
                    <Clock class="h-4 w-4" />
                    服务时间：周一至周五 9:00-18:00
                  </li>
                </ul>
              </div>
            </div>
          </section>
        </div>
      </CardContent>
    </Card>

    <div class="flex flex-col sm:flex-row gap-4 justify-center">
      <Button @click="$router.go(-1)" variant="outline">
        <ArrowLeft class="h-4 w-4 mr-2" />
        返回
      </Button>
      <Button @click="scrollToTop" variant="secondary">
        <ArrowUp class="h-4 w-4 mr-2" />
        回到顶部
      </Button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Card, CardContent } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Separator } from '@/components/ui/separator'
import {
  FileText,
  Users,
  MessageSquare,
  Shield,
  AlertTriangle,
  Scale,
  Clock,
  Mail,
  MapPin,
  ArrowLeft,
  ArrowUp
} from 'lucide-vue-next'

const lastUpdated = ref('2025年10月4日')

const scrollToTop = () => {
  window.scrollTo({ top: 0, behavior: 'smooth' })
}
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
  }

  .prose h3 {
    font-size: 16px;
  }
}
</style>