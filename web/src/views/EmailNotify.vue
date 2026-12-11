<template>
  <div class="page">
    <header class="page__header">
      <div>
        <div class="page__title-row">
          <h1 class="page__title">邮件通知</h1>
        </div>
        <p class="page__subtitle">配置 SMTP，用于发送测试邮件与后续的通知消息（也可在「面板设置 → 邮件通知」中找到）</p>
      </div>
    </header>
    <EmailNotifyPanel />
  </div>
</template>

<script setup>
import EmailNotifyPanel from './email/EmailNotifyPanel.vue'
</script>
