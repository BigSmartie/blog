<template>
  <main class="not-found">
    <div class="not-found__inner">
      <p class="page-eyebrow">ERROR · 404</p>
      <h1 class="not-found__title">页面不存在</h1>
      <p class="not-found__desc">你访问的链接可能已失效，或该篇内容尚未公开。</p>
      <router-link to="/" class="btn btn--primary" style="margin-top: 28px">
        返回首页
      </router-link>
    </div>
  </main>
</template>

<style scoped>
.not-found {
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 32px;
  background: var(--c-bg);
}

.not-found__inner {
  max-width: 420px;
  text-align: center;
}

.not-found__title {
  font-family: var(--font-serif);
  font-size: clamp(32px, 5vw, 44px);
  font-weight: 500;
  color: var(--c-text);
}

.not-found__desc {
  margin-top: 12px;
  font-size: 14.5px;
  color: var(--c-text-2);
}
</style>
