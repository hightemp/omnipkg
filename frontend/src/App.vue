<script setup lang="ts"></script>

<template>
  <div style="font-family: system-ui, -apple-system, Segoe UI, Roboto, Ubuntu, Cantarell, Noto Sans, sans-serif">
    <header style="display:flex; gap:12px; align-items:center; padding:12px 16px; border-bottom: 1px solid #ddd">
      <strong>omnipkg</strong>
      <nav style="display:flex; gap:12px">
        <RouterLink to="/">Home</RouterLink>
        <RouterLink to="/search">Search</RouterLink>
        <RouterLink to="/installed">Installed</RouterLink>
        <RouterLink to="/catalog">Catalog</RouterLink>
        <RouterLink to="/jobs">Jobs</RouterLink>
        <RouterLink to="/sources">Sources</RouterLink>
        <RouterLink to="/repos">Repositories</RouterLink>
      </nav>
    </header>
    <main style="padding: 16px">
      <RouterView />
    </main>
  </div>
</template>
