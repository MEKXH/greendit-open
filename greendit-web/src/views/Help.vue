<template>
  <div class="container max-w-4xl mx-auto px-3 sm:px-4 py-8">
    <div class="mb-8">
      <h1 class="text-3xl font-bold mb-2">帮助中心</h1>
      <p class="text-muted-foreground">最后更新：{{ lastUpdated }}</p>
    </div>

    <Card class="mb-6">
      <CardContent>
        <div class="prose prose-gray max-w-none">
          <section class="mb-8">
            <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
              <HelpCircle class="h-5 w-5" />
              1. 快速入门
            </h2>
            <div class="space-y-6">
              <div>
                <h3 class="font-medium mb-3">如何注册账户？</h3>
                <p class="text-sm text-muted-foreground mb-2">
                  Greendit
                  是一个开放的社区平台，注册后您可以创建内容、参与讨论并建立自己的社区。
                </p>
                <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                  <li>点击页面右上角的"注册"按钮</li>
                  <li>填写用户名（将成为您的唯一标识，如 u/张三）</li>
                  <li>提供有效的邮箱地址（用于账户验证和重要通知）</li>
                  <li>设置安全密码（建议包含字母、数字和特殊字符）</li>
                  <li>同意服务条款后点击"创建账户"</li>
                  <li>前往邮箱查收验证邮件并点击验证链接</li>
                  <li>验证成功后即可正常使用所有功能</li>
                </ul>
                <div class="mt-3 p-3 bg-blue-50 dark:bg-blue-950/20 rounded-lg">
                  <p class="text-xs text-blue-700 dark:text-blue-300">
                    💡
                    提示：用户名一旦设置无法修改，请谨慎选择。建议使用容易记忆且能代表您个人风格的名称。
                  </p>
                </div>
              </div>

              <div>
                <h3 class="font-medium mb-3">如何发布帖子？</h3>
                <p class="text-sm text-muted-foreground mb-2">
                  发布优质内容是参与社区的重要方式。Greendit
                  支持文本、图片和链接类型的帖子。
                </p>
                <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                  <li>登录后点击主页面的"发布"按钮或社区页面的"发帖"按钮</li>
                  <li>选择要发布的目标社区（每个社区可能有不同的发帖规则）</li>
                  <li>填写吸引人的标题（建议控制在20-50字，清晰表达主题）</li>
                  <li>
                    编写详细内容：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>支持 Markdown 格式（如粗体、斜体、链接等）</li>
                      <li>可以上传图片作为配图</li>
                      <li>可以添加外部链接</li>
                    </ul>
                  </li>
                  <li>选择合适的帖子分类或标签（帮助其他用户找到您的内容）</li>
                  <li>预览帖子效果，确认无误后点击"发布"</li>
                </ul>
                <div class="mt-3 p-3 bg-green-50 dark:bg-green-950/20 rounded-lg">
                  <p class="text-xs text-green-700 dark:text-green-300">
                    ✅
                    发帖建议：遵守社区规则，提供有价值的内容，使用适当的标题和标签，与社区成员友好互动。
                  </p>
                </div>
              </div>

              <div>
                <h3 class="font-medium mb-3">如何浏览和搜索内容？</h3>
                <p class="text-sm text-muted-foreground mb-2">
                  Greendit 提供多种方式帮助您发现感兴趣的内容和社区。
                </p>
                <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                  <li>使用首页的排序选项：热门、最新、上升等</li>
                  <li>通过搜索栏查找特定关键词的帖子和社区</li>
                  <li>浏览"社区"页面发现新的兴趣社区</li>
                  <li>关注感兴趣的用户查看他们的最新动态</li>
                  <li>使用标签系统筛选相关主题的内容</li>
                  <li>保存喜欢的帖子到个人收藏夹</li>
                </ul>
              </div>
            </div>
          </section>

          <Separator class="my-6" />

          <section class="mb-8">
            <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
              <Users class="h-5 w-5" />
              2. 社区功能
            </h2>
            <div class="space-y-6">
              <div>
                <h3 class="font-medium mb-3">如何创建社区？</h3>
                <p class="text-sm text-muted-foreground mb-2">
                  创建社区让您能够围绕特定主题建立专属的讨论空间，吸引志同道合的用户参与。
                </p>
                <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                  <li>导航到"社区"页面，点击"创建社区"按钮</li>
                  <li>
                    填写社区基本信息：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>
                        社区名称（将显示为 g/您的社区名，不能与现有社区重复）
                      </li>
                      <li>社区标题（对社区的简短描述，显示在社区卡片上）</li>
                      <li>详细描述（解释社区的主题、规则和目标）</li>
                    </ul>
                  </li>
                  <li>
                    选择社区类型：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>公开社区：任何人都可以查看和加入</li>
                      <li>私有社区：需要邀请或申请才能加入</li>
                    </ul>
                  </li>
                  <li>
                    上传社区头像和banner图（可选，建议使用清晰的代表性图片）
                  </li>
                  <li>设置社区规则和发帖指南</li>
                  <li>完成创建后，您将成为社区管理员</li>
                </ul>
                <div class="mt-3 p-3 bg-yellow-50 dark:bg-yellow-950/20 rounded-lg">
                  <p class="text-xs text-yellow-700 dark:text-yellow-300">
                    ⚠️
                    注意：社区名称创建后无法修改，请确保名称准确反映社区主题。建议先搜索确认名称未被占用。
                  </p>
                </div>
              </div>

              <div>
                <h3 class="font-medium mb-3">如何加入和参与社区？</h3>
                <p class="text-sm text-muted-foreground mb-2">
                  加入感兴趣的社区是发现优质内容和结识朋友的最佳方式。
                </p>
                <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                  <li>
                    发现社区的方式：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>浏览"社区"页面查看推荐和热门社区</li>
                      <li>通过搜索功能查找特定主题的社区</li>
                      <li>在帖子详情页点击社区名称进入</li>
                      <li>查看其他用户的社区参与记录</li>
                    </ul>
                  </li>
                  <li>
                    加入流程：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>点击社区名称进入社区详情页</li>
                      <li>查看社区描述、规则和最新帖子</li>
                      <li>点击"加入社区"按钮（公开社区立即生效）</li>
                      <li>私有社区需等待管理员审核通过</li>
                    </ul>
                  </li>
                  <li>
                    参与社区活动：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>发布符合社区主题的优质帖子</li>
                      <li>积极参与讨论，回复他人的帖子</li>
                      <li>遵守社区规则，维护良好氛围</li>
                      <li>分享有价值的资源和见解</li>
                    </ul>
                  </li>
                </ul>
              </div>

              <div>
                <h3 class="font-medium mb-3">社区管理功能</h3>
                <p class="text-sm text-muted-foreground mb-2">
                  作为社区创建者或管理员，您拥有维护社区秩序和发展的全面权限。
                </p>
                <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                  <li>
                    基础设置管理：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>编辑社区描述、规则和公告</li>
                      <li>更新社区头像和banner图</li>
                      <li>设置社区标签和分类系统</li>
                      <li>配置发帖权限和审核规则</li>
                    </ul>
                  </li>
                  <li>
                    成员管理：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>审核新成员的加入申请</li>
                      <li>设置和管理版主权限</li>
                      <li>处理成员违规行为（警告、暂时封禁、永久移除）</li>
                      <li>查看成员活动统计和贡献度</li>
                    </ul>
                  </li>
                  <li>
                    内容管理：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>审核和管理帖子（置顶、删除、锁定）</li>
                      <li>处理用户举报的不当内容</li>
                      <li>设置自动过滤规则</li>
                      <li>管理社区专属标签和分类</li>
                    </ul>
                  </li>
                </ul>
                <div class="mt-3 p-3 bg-green-50 dark:bg-green-950/20 rounded-lg">
                  <p class="text-xs text-green-700 dark:text-green-300">
                    🌟
                    管理技巧：定期与社区成员互动，及时回应反馈，制定清晰的社区规则，鼓励优质内容创作。
                  </p>
                </div>
              </div>
            </div>
          </section>

          <Separator class="my-6" />

          <section class="mb-8">
            <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
              <MessageSquare class="h-5 w-5" />
              3. 互动功能
            </h2>
            <div class="space-y-6">
              <div>
                <h3 class="font-medium mb-3">点赞和投票系统</h3>
                <p class="text-sm text-muted-foreground mb-2">
                  Greendit
                  的投票系统帮助优质内容获得更多曝光，同时让社区自我调节内容质量。
                </p>
                <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                  <li>
                    投票操作：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>点击向上箭头(↑)表示赞成和支持</li>
                      <li>点击向下箭头(↓)表示反对或认为内容无价值</li>
                      <li>再次点击可以取消投票</li>
                      <li>投票会影响帖子和评论的排序位置</li>
                    </ul>
                  </li>
                  <li>
                    投票原则：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>赞成：内容有价值、有趣、有用或促进讨论</li>
                      <li>反对：内容无关、误导、低质量或违反规则</li>
                      <li>避免因个人偏好而非内容质量投票</li>
                      <li>尊重不同观点，理性参与投票</li>
                    </ul>
                  </li>
                  <li>
                    声望系统：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>获得赞成票会增加您的声望值</li>
                      <li>高声望用户的投票权重更大</li>
                      <li>声望反映您在社区中的贡献度</li>
                    </ul>
                  </li>
                </ul>
              </div>

              <div>
                <h3 class="font-medium mb-3">评论和讨论</h3>
                <p class="text-sm text-muted-foreground mb-2">
                  评论系统是 Greendit 互动的核心，支持层级回复和丰富的文本格式。
                </p>
                <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                  <li>
                    发表评论：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>在帖子下方的评论框中输入您的想法</li>
                      <li>支持 Markdown 格式（粗体、斜体、链接、代码等）</li>
                      <li>可以提及其他用户（@用户名）</li>
                      <li>支持插入链接、图片和代码块</li>
                    </ul>
                  </li>
                  <li>
                    回复评论：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>点击评论下的"回复"按钮</li>
                      <li>支持多层级嵌套回复</li>
                      <li>被回复者会收到通知</li>
                      <li>可以回复自己的评论进行补充</li>
                    </ul>
                  </li>
                  <li>
                    评论管理：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>编辑自己发布的评论（会显示编辑标记）</li>
                      <li>删除自己的评论</li>
                      <li>举报违规评论给管理员处理</li>
                      <li>收起长评论或争议性讨论</li>
                    </ul>
                  </li>
                </ul>
                <div class="mt-3 p-3 bg-blue-50 dark:bg-blue-950/20 rounded-lg">
                  <p class="text-xs text-blue-700 dark:text-blue-300">
                    💬
                    评论技巧：保持友善和建设性，提供有价值的信息，避免人身攻击，尊重不同观点。
                  </p>
                </div>
              </div>

              <div>
                <h3 class="font-medium mb-3">私信和即时通讯</h3>
                <p class="text-sm text-muted-foreground mb-2">
                  私信功能让您能够与其他用户进行一对一的私密交流。
                </p>
                <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                  <li>
                    发起私信：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>访问用户主页，点击"发消息"按钮</li>
                      <li>或在消息页面点击"新建对话"</li>
                      <li>输入用户名搜索要联系的人</li>
                      <li>发送您的第一条消息开始对话</li>
                    </ul>
                  </li>
                  <li>
                    消息功能：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>支持发送文字消息和链接</li>
                      <li>支持表情符号和基本格式</li>
                      <li>显示消息发送时间和阅读状态</li>
                      <li>可以删除自己发送的消息</li>
                    </ul>
                  </li>
                  <li>
                    对话管理：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>在消息页面查看所有对话列表</li>
                      <li>搜索历史消息内容</li>
                      <li>屏蔽或举报骚扰用户</li>
                      <li>设置消息通知偏好</li>
                    </ul>
                  </li>
                </ul>
              </div>

              <div>
                <h3 class="font-medium mb-3">通知和关注系统</h3>
                <p class="text-sm text-muted-foreground mb-2">
                  通知系统确保您不会错过重要的互动和更新。
                </p>
                <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                  <li>
                    通知类型：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>帖子和评论的回复通知</li>
                      <li>收到的点赞和投票通知</li>
                      <li>私信和提及通知</li>
                      <li>关注的用户和社区更新</li>
                      <li>系统公告和重要消息</li>
                    </ul>
                  </li>
                  <li>
                    关注功能：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>关注感兴趣的用户查看他们的最新动态</li>
                      <li>加入社区自动关注社区更新</li>
                      <li>在个人主页查看关注列表</li>
                      <li>取消关注不再感兴趣的内容</li>
                    </ul>
                  </li>
                  <li>
                    通知设置：
                    <ul class="list-disc list-inside ml-6 mt-1 space-y-1 text-xs">
                      <li>在设置页面自定义通知偏好</li>
                      <li>选择接收邮件通知的类型</li>
                      <li>设置免打扰时间段</li>
                      <li>控制推送通知的频率</li>
                    </ul>
                  </li>
                </ul>
              </div>
            </div>
          </section>

          <Separator class="my-6" />

          <section class="mb-8">
            <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
              <Settings class="h-5 w-5" />
              4. 账户设置
            </h2>
            <div class="space-y-4">
              <div>
                <h3 class="font-medium mb-2">个人资料设置</h3>
                <ul class="list-disc list-inside space-y-1 text-sm">
                  <li>在个人页面点击"编辑资料"</li>
                  <li>修改用户名、头像和个人简介</li>
                  <li>设置个人标签和兴趣</li>
                  <li>调整隐私设置</li>
                </ul>
              </div>
              <div>
                <h3 class="font-medium mb-2">安全设置</h3>
                <ul class="list-disc list-inside space-y-1 text-sm">
                  <li>定期更改密码</li>
                  <li>启用两步验证（推荐）</li>
                  <li>查看登录记录</li>
                  <li>管理已连接的应用</li>
                </ul>
              </div>
            </div>
          </section>

          <Separator class="my-6" />

          <section class="mb-8">
            <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
              <AlertCircle class="h-5 w-5" />
              5. 常见问题
            </h2>
            <div class="space-y-6">
              <div>
                <h3 class="font-medium mb-3">账户和登录问题</h3>
                <div class="space-y-4">
                  <div>
                    <h4 class="font-medium text-sm mb-2">忘记密码怎么办？</h4>
                    <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                      <li>在登录页面点击"忘记密码"链接</li>
                      <li>输入您注册时使用的邮箱地址</li>
                      <li>查收邮件中的重置密码链接（可能在垃圾邮件中）</li>
                      <li>点击链接设置新密码，密码需要8位以上</li>
                      <li>如果没有收到邮件，请联系客服获得帮助</li>
                    </ul>
                  </div>
                  <div>
                    <h4 class="font-medium text-sm mb-2">
                      账户被限制或封禁怎么办？
                    </h4>
                    <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                      <li>查看通知页面了解具体的限制原因</li>
                      <li>如果是误判，可以通过邮件申请复审</li>
                      <li>严重违规的账户可能被永久封禁</li>
                      <li>临时限制通常会在指定时间后自动解除</li>
                    </ul>
                  </div>
                  <div>
                    <h4 class="font-medium text-sm mb-2">如何更改用户名？</h4>
                    <p class="text-sm ml-4 text-muted-foreground">
                      很抱歉，用户名一旦设置就无法更改。这是为了维护用户身份的一致性和避免混淆。如果确有需要，您可以注册新账户，但无法转移现有的帖子、评论和声望。
                    </p>
                  </div>
                </div>
              </div>

              <div>
                <h3 class="font-medium mb-3">发帖和内容问题</h3>
                <div class="space-y-4">
                  <div>
                    <h4 class="font-medium text-sm mb-2">
                      为什么我的帖子没有显示？
                    </h4>
                    <p class="text-sm mb-2 ml-4 text-muted-foreground">
                      可能的原因包括：
                    </p>
                    <ul class="list-disc list-inside space-y-1 text-sm ml-8">
                      <li>帖子正在等待社区管理员审核（特别是新用户）</li>
                      <li>内容可能违反了社区规则或平台政策</li>
                      <li>包含的链接或图片被自动过滤</li>
                      <li>网络连接问题导致发布失败</li>
                      <li>社区设置了发帖限制（如最低声望要求）</li>
                    </ul>
                    <p class="text-sm mt-2 ml-4 text-muted-foreground">
                      解决方案：刷新页面检查，联系社区管理员，或重新编辑发布。
                    </p>
                  </div>
                  <div>
                    <h4 class="font-medium text-sm mb-2">
                      如何编辑或删除已发布的内容？
                    </h4>
                    <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                      <li>在您的帖子或评论下方找到"编辑"按钮</li>
                      <li>编辑后的内容会显示"已编辑"标记</li>
                      <li>点击"删除"可以移除内容（无法恢复）</li>
                      <li>已被回复的评论删除后会保留"[已删除]"占位</li>
                      <li>超过一定时间后可能无法编辑（各社区规则不同）</li>
                    </ul>
                  </div>
                  <div>
                    <h4 class="font-medium text-sm mb-2">
                      支持哪些文件格式上传？
                    </h4>
                    <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                      <li>图片：JPG、PNG、GIF、WebP（最大10MB）</li>
                      <li>不支持直接上传视频文件，可使用外部链接</li>
                      <li>建议压缩大图片以提高加载速度</li>
                      <li>确保上传的图片不违反版权或隐私规定</li>
                    </ul>
                  </div>
                </div>
              </div>

              <div>
                <h3 class="font-medium mb-3">社区和互动问题</h3>
                <div class="space-y-4">
                  <div>
                    <h4 class="font-medium text-sm mb-2">如何举报不当内容？</h4>
                    <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                      <li>点击帖子或评论旁边的"..."菜单按钮</li>
                      <li>选择"举报"选项</li>
                      <li>
                        选择最符合的举报原因（垃圾信息、仇恨言论、版权侵犯等）
                      </li>
                      <li>提供详细的举报说明（可选但推荐）</li>
                      <li>管理员会在24-48小时内处理举报</li>
                    </ul>
                    <div class="mt-2 p-2 bg-red-50 dark:bg-red-950/20 rounded">
                      <p class="text-xs text-red-700 dark:text-red-300">
                        ⚠️ 虚假举报可能导致您的举报权限被限制。
                      </p>
                    </div>
                  </div>
                  <div>
                    <h4 class="font-medium text-sm mb-2">
                      为什么无法加入某个社区？
                    </h4>
                    <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                      <li>私有社区需要管理员审核和邀请</li>
                      <li>您可能被该社区封禁</li>
                      <li>社区可能设置了加入条件（如声望要求）</li>
                      <li>社区已停止接收新成员</li>
                      <li>联系社区管理员了解具体原因</li>
                    </ul>
                  </div>
                  <div>
                    <h4 class="font-medium text-sm mb-2">
                      声望值是如何计算的？
                    </h4>
                    <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                      <li>发布的帖子获得赞成票：+1 声望</li>
                      <li>发布的评论获得赞成票：+1 声望</li>
                      <li>收到反对票：-1 声望</li>
                      <li>高质量内容可能获得额外声望奖励</li>
                      <li>违规行为可能导致声望扣除</li>
                      <li>声望影响您在社区中的权限和信誉</li>
                    </ul>
                  </div>
                </div>
              </div>

              <div>
                <h3 class="font-medium mb-3">技术和使用问题</h3>
                <div class="space-y-4">
                  <div>
                    <h4 class="font-medium text-sm mb-2">
                      页面加载缓慢或出错怎么办？
                    </h4>
                    <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                      <li>刷新页面或清除浏览器缓存</li>
                      <li>检查网络连接状态</li>
                      <li>尝试使用无痕模式浏览</li>
                      <li>禁用浏览器扩展后重试</li>
                      <li>如果问题持续存在，请联系技术支持</li>
                    </ul>
                  </div>
                  <div>
                    <h4 class="font-medium text-sm mb-2">
                      移动设备使用体验问题
                    </h4>
                    <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                      <li>建议使用最新版本的移动浏览器</li>
                      <li>在设置中开启"桌面视图"以获得完整功能</li>
                      <li>某些功能在移动端可能有限制</li>
                      <li>考虑使用平板电脑获得更好的体验</li>
                    </ul>
                  </div>
                  <div>
                    <h4 class="font-medium text-sm mb-2">
                      如何获得更好的浏览体验？
                    </h4>
                    <ul class="list-disc list-inside space-y-1 text-sm ml-4">
                      <li>在设置中调整主题（浅色/深色模式）</li>
                      <li>自定义通知偏好减少干扰</li>
                      <li>使用快捷键提高操作效率</li>
                      <li>关注感兴趣的社区和用户</li>
                      <li>利用收藏功能保存重要内容</li>
                    </ul>
                  </div>
                </div>
              </div>
            </div>
          </section>

          <Separator class="my-6" />

          <section class="mb-8">
            <h2 class="text-xl font-semibold mb-4 flex items-center gap-2">
              <Phone class="h-5 w-5" />
              6. 联系我们
            </h2>
            <div class="space-y-3">
              <p class="text-sm">
                如果您遇到问题或需要进一步帮助，请通过以下方式联系我们：
              </p>
              <div class="bg-muted/50 p-4 rounded-lg">
                <ul class="space-y-2 text-sm">
                  <li class="flex items-center gap-2">
                    <Mail class="h-4 w-4" />
                    客服邮箱：support@greendit.com
                  </li>
                  <li class="flex items-center gap-2">
                    <HelpCircle class="h-4 w-4" />
                    在线帮助：点击右下角帮助按钮
                  </li>
                  <li class="flex items-center gap-2">
                    <Clock class="h-4 w-4" />
                    服务时间：周一至周五 9:00-18:00
                  </li>
                  <li class="flex items-center gap-2">
                    <Zap class="h-4 w-4" />
                    紧急问题：24小时内回复
                  </li>
                </ul>
              </div>
              <div class="mt-4 p-4 bg-blue-50 dark:bg-blue-950/20 rounded-lg">
                <p class="text-sm font-medium text-blue-800 dark:text-blue-200 mb-2">
                  💡 提示：提交问题时请提供详细信息
                </p>
                <ul class="list-disc list-inside space-y-1 text-xs text-blue-700 dark:text-blue-300">
                  <li>详细描述遇到的问题</li>
                  <li>提供错误截图（如有）</li>
                  <li>说明使用的设备和浏览器</li>
                  <li>提供用户名便于我们定位</li>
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
import { ref } from "vue";
import { Card, CardContent } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import {
  HelpCircle,
  Users,
  MessageSquare,
  Settings,
  AlertCircle,
  Phone,
  Mail,
  Clock,
  Zap,
  ArrowLeft,
  ArrowUp,
} from "lucide-vue-next";

const lastUpdated = ref("2024年1月15日");

const scrollToTop = () => {
  window.scrollTo({ top: 0, behavior: "smooth" });
};
</script>

<style scoped>
.prose {
  color: var(--foreground);
}

.prose h2 {
  color: var(--foreground);
  border-bottom: 1px solid var(--border);
  padding-bottom: 0.5rem;
}

.prose h3 {
  color: var(--foreground);
}

.prose p {
  margin-bottom: 1rem;
  line-height: 1.6;
}

.prose ul li {
  color: var(--muted-foreground);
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
