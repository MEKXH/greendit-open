<template>
    <div class="container max-w-4xl mx-auto px-3 sm:px-4 py-8">
        <div class="mb-8">
            <h1 class="text-3xl font-bold mb-2">隐私政策</h1>
            <p class="text-muted-foreground">最后更新：{{ lastUpdated }}</p>
        </div>

        <Card class="mb-6">
            <CardContent>
                <div class="prose prose-gray max-w-none">
                    <section class="mb-8">
                        <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
                            <Shield class="h-5 w-5" />
                            1. 引言
                        </h2>
                        <p class="mb-4">
                            Greendit（以下简称"我们"）非常重视您的隐私。本隐私政策解释了我们如何收集、使用、披露和保护您的信息。
                        </p>
                        <p>
                            通过使用我们的服务，您同意按照本隐私政策收集和使用您的信息。如有任何疑问，请联系我们。
                        </p>
                    </section>

                    <Separator class="my-6" />

                    <section class="mb-8">
                        <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
                            <Database class="h-5 w-5" />
                            2. 我们收集的信息
                        </h2>
                        <div class="space-y-4">
                            <div>
                                <h3 class="font-medium mb-2">您提供的信息</h3>
                                <ul class="list-disc list-inside space-y-1 text-sm">
                                    <li>账户注册信息（用户名、邮箱地址、密码）</li>
                                    <li>个人资料信息（头像、个人简介等）</li>
                                    <li>您发布的内容和评论</li>
                                    <li>与我们联系时提供的信息</li>
                                </ul>
                            </div>
                            <div>
                                <h3 class="font-medium mb-2">自动收集的信息</h3>
                                <ul class="list-disc list-inside space-y-1 text-sm">
                                    <li>设备信息（IP地址、浏览器类型、操作系统）</li>
                                    <li>使用数据（访问时间、页面浏览记录、功能使用情况）</li>
                                    <li>Cookies和类似技术收集的信息</li>
                                    <li>位置信息（如果您选择提供）</li>
                                </ul>
                            </div>
                        </div>
                    </section>

                    <Separator class="my-6" />

                    <section class="mb-8">
                        <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
                            <Target class="h-5 w-5" />
                            3. 信息的使用方式
                        </h2>
                        <div class="space-y-3">
                            <p class="text-sm">
                                我们使用收集的信息来：
                            </p>
                            <ul class="list-disc list-inside space-y-1 text-sm">
                                <li>提供、维护和改进我们的服务</li>
                                <li>处理您的注册和账户管理</li>
                                <li>个性化您的体验和内容推荐</li>
                                <li>与您沟通服务更新和重要通知</li>
                                <li>检测和防止欺诈、安全威胁</li>
                                <li>遵守法律法规要求</li>
                                <li>分析使用趋势和改进服务质量</li>
                            </ul>
                        </div>
                    </section>

                    <Separator class="my-6" />

                    <section class="mb-8">
                        <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
                            <Share class="h-5 w-5" />
                            4. 信息共享和披露
                        </h2>
                        <div class="space-y-3">
                            <p class="text-sm">
                                我们不会出售、出租或以其他方式披露您的个人信息，除非：
                            </p>
                            <ul class="list-disc list-inside space-y-1 text-sm">
                                <li>获得您的明确同意</li>
                                <li>遵守法律法规要求</li>
                                <li>保护我们的权利、财产或安全</li>
                                <li>与服务提供商共享（仅用于提供服务）</li>
                                <li>涉及业务转让或合并</li>
                            </ul>
                            <p class="text-sm">
                                您的公开内容（如帖子和评论）对其他用户可见。
                            </p>
                        </div>
                    </section>

                    <Separator class="my-6" />

                    <section class="mb-8">
                        <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
                            <Cookie class="h-5 w-5" />
                            5. Cookies和跟踪技术
                        </h2>
                        <div class="space-y-3">
                            <p class="text-sm">
                                我们使用Cookies和类似技术来：
                            </p>
                            <ul class="list-disc list-inside space-y-1 text-sm">
                                <li>保持您的登录状态</li>
                                <li>记住您的偏好设置</li>
                                <li>分析网站使用情况</li>
                                <li>提供个性化内容</li>
                            </ul>
                            <p class="text-sm">
                                您可以通过浏览器设置管理Cookies偏好。
                            </p>
                        </div>
                    </section>

                    <Separator class="my-6" />

                    <section class="mb-8">
                        <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
                            <Lock class="h-5 w-5" />
                            6. 数据安全
                        </h2>
                        <div class="space-y-3">
                            <p class="text-sm">
                                我们采取合理的安全措施保护您的信息：
                            </p>
                            <ul class="list-disc list-inside space-y-1 text-sm">
                                <li>使用加密技术保护数据传输和存储</li>
                                <li>定期安全审计和漏洞扫描</li>
                                <li>限制访问权限到需要知晓的人员</li>
                                <li>定期备份数据以防止丢失</li>
                            </ul>
                            <p class="text-sm">
                                然而，互联网传输并非100%安全，我们无法保证绝对安全。
                            </p>
                        </div>
                    </section>

                    <Separator class="my-6" />

                    <section class="mb-8">
                        <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
                            <UserCheck class="h-5 w-5" />
                            7. 您的权利
                        </h2>
                        <div class="space-y-3">
                            <p class="text-sm">
                                根据适用法律法规，您拥有以下权利：
                            </p>
                            <ul class="list-disc list-inside space-y-1 text-sm">
                                <li>访问我们持有的您的个人信息</li>
                                <li>更正不准确或不完整的个人信息</li>
                                <li>删除您的个人信息（在某些情况下）</li>
                                <li>限制或反对处理您的个人信息</li>
                                <li>数据可移植性</li>
                                <li>撤回同意（如果适用）</li>
                            </ul>
                            <p class="text-sm">
                                要行使这些权利，请通过下方联系方式与我们联系。
                            </p>
                        </div>
                    </section>

                    <Separator class="my-6" />

                    <section class="mb-8">
                        <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
                            <Clock class="h-5 w-5" />
                            8. 政策更新
                        </h2>
                        <div class="space-y-3">
                            <p class="text-sm">
                                我们可能会不时更新本隐私政策。重大变更将：
                            </p>
                            <ul class="list-disc list-inside space-y-1 text-sm">
                                <li>通过网站通知或电子邮件告知您</li>
                                <li>在网站上发布更新版本</li>
                                <li>更新"最后更新"日期</li>
                            </ul>
                            <p class="text-sm">
                                继续使用我们的服务即表示您接受更新后的政策。
                            </p>
                        </div>
                    </section>

                    <Separator class="my-6" />

                    <section class="mb-8">
                        <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
                            <Mail class="h-5 w-5" />
                            9. 联系我们
                        </h2>
                        <div class="space-y-3">
                            <p class="text-sm">
                                如果您对本隐私政策有任何疑问、意见或请求，请通过以下方式联系我们：
                            </p>
                            <div class="bg-muted/50 p-4 rounded-lg">
                                <ul class="space-y-2 text-sm">
                                    <li class="flex items-center gap-2">
                                        <Mail class="h-4 w-4" />
                                        邮箱：privacy@greendit.com
                                    </li>
                                    <li class="flex items-center gap-2">
                                        <MapPin class="h-4 w-4" />
                                        地址：中国大陆
                                    </li>
                                    <li class="flex items-center gap-2">
                                        <Clock class="h-4 w-4" />
                                        响应时间：我们将在5个工作日内回复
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
    Shield,
    Database,
    Target,
    Share,
    Cookie,
    Lock,
    UserCheck,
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