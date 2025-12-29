<script setup lang="ts"></script>

<template>
  <div class="app-shell">
    <header class="app-navbar">
      <nav class="container-xxl d-flex align-items-center gap-3 py-3">
        <span class="brand-chip">omnipkg</span>
        <div class="d-flex flex-wrap gap-3">
          <RouterLink to="/" active-class="nav-active" exact-active-class="nav-active">Home</RouterLink>
          <RouterLink to="/search" active-class="nav-active">Search</RouterLink>
          <RouterLink to="/installed" active-class="nav-active">Installed</RouterLink>
          <RouterLink to="/catalog" active-class="nav-active">Catalog</RouterLink>
          <RouterLink to="/jobs" active-class="nav-active">Jobs</RouterLink>
          <RouterLink to="/sources" active-class="nav-active">Sources</RouterLink>
          <RouterLink to="/repos" active-class="nav-active">Repositories</RouterLink>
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
