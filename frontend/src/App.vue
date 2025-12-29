<script setup lang="ts"></script>

<template>
  <div class="app-shell">
    <header class="app-navbar">
      <nav class="container-xxl d-flex align-items-center gap-3 py-3">
        <span class="brand-chip">omnipkg</span>
        <div class="d-flex flex-wrap gap-3">
          <RouterLink to="/">Home</RouterLink>
          <RouterLink to="/search">Search</RouterLink>
          <RouterLink to="/installed">Installed</RouterLink>
          <RouterLink to="/catalog">Catalog</RouterLink>
          <RouterLink to="/jobs">Jobs</RouterLink>
          <RouterLink to="/sources">Sources</RouterLink>
          <RouterLink to="/repos">Repositories</RouterLink>
        </div>
      </nav>
    </header>
    <main class="container-xxl content-wrap">
      <transition name="page-transition" mode="out-in">
        <RouterView />
      </transition>
    </main>
  </div>
</template>
