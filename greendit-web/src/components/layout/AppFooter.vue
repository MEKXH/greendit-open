<template>
  <footer class="bg-card border-t border-border mt-auto shrink-0">
    <div class="container mx-auto px-4 py-3 md:py-6">
      <div class="grid grid-cols-2 md:grid-cols-4 gap-4 md:gap-8">
        <div class="col-span-2 md:col-span-2">
          <div class="flex items-center mb-1 md:mb-2">
            <span class="text-xl md:text-2xl font-bold text-primary">Greendit</span>
          </div>
          <p class="text-muted-foreground mb-2 md:mb-3 max-w-md text-sm md:text-base hidden md:block">
            一个开放、自由的论坛社区，让每个人都能找到属于自己的讨论空间。
          </p>
          <div class="flex space-x-4">
            <a href="https://github.com/MEKXH/greendit" target="_blank" rel="noopener noreferrer" aria-label="GitHub"
              class="text-gray-400 dark:text-muted-foreground hover:text-primary transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 outline-none rounded-sm">
              <Github class="w-4 h-4 md:w-5 md:h-5" aria-hidden="true" />
            </a>
            <a href="https://x.com" target="_blank" rel="noopener noreferrer" aria-label="Twitter/X"
              class="text-gray-400 dark:text-muted-foreground hover:text-primary transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 outline-none rounded-sm">
              <Twitter class="w-4 h-4 md:w-5 md:h-5" aria-hidden="true" />
            </a>
            <a href="mailto:nokkaya01@gmail.com" aria-label="Email Us"
              class="text-gray-400 dark:text-muted-foreground hover:text-primary transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 outline-none rounded-sm">
              <Mail class="w-4 h-4 md:w-5 md:h-5" aria-hidden="true" />
            </a>
          </div>
        </div>

        <div class="hidden md:block">
          <h3 class="text-sm font-semibold text-foreground mb-2">社区</h3>
          <ul class="space-y-2">
            <li><router-link to="/communities"
                class="text-sm text-muted-foreground hover:text-primary transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 outline-none rounded-sm">浏览社区</router-link>
            </li>
            <li><router-link to="/create-community"
                class="text-sm text-muted-foreground hover:text-primary transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 outline-none rounded-sm">创建社区</router-link>
            </li>
            <li><router-link to="/community-guidelines"
                class="text-sm text-muted-foreground hover:text-primary transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 outline-none rounded-sm">社区准则</router-link>
            </li>
          </ul>
        </div>

        <div class="hidden md:block">
          <h3 class="text-sm font-semibold text-foreground mb-2">支持</h3>
          <ul class="space-y-2">
            <li><router-link to="/help" class="text-sm text-muted-foreground hover:text-primary transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 outline-none rounded-sm">帮助中心</router-link>
            </li>
            <li><router-link to="/contact-us"
                class="text-sm text-muted-foreground hover:text-primary transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 outline-none rounded-sm">联系我们</router-link>
            </li>
            <li><router-link to="/feedback"
                class="text-sm text-muted-foreground hover:text-primary transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 outline-none rounded-sm">意见反馈</router-link>
            </li>
          </ul>
        </div>
      </div>

      <div class="mt-3 md:mt-6 pt-3 md:pt-6 border-t border-border">
        <div class="flex flex-col md:flex-row justify-between items-center">
          <p class="text-xs md:text-sm text-muted-foreground">
            © {{ currentYear }} Greendit
          </p>
          <div class="flex space-x-4 md:space-x-6 mt-2 md:mt-0 md:pr-54">
            <router-link to="/privacy-policy"
              class="text-xs md:text-sm text-muted-foreground hover:text-primary transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 outline-none rounded-sm">隐私政策</router-link>
            <router-link to="/terms"
              class="text-xs md:text-sm text-muted-foreground hover:text-primary transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 outline-none rounded-sm">服务条款</router-link>
            <router-link to="/contact-us"
              class="text-xs md:text-sm text-muted-foreground hover:text-primary transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 outline-none rounded-sm">联系我们</router-link>
          </div>
        </div>
      </div>
    </div>
  </footer>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Github, Twitter, Mail } from 'lucide-vue-next'

const currentYear = computed(() => new Date().getFullYear())
</script>