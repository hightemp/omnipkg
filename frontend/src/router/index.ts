import { createRouter, createWebHistory } from 'vue-router'

import HomeView from '../views/HomeView.vue'
import SourcesView from '../views/SourcesView.vue'
import SearchView from '../views/SearchView.vue'
import PackageView from '../views/PackageView.vue'
import InstalledView from '../views/InstalledView.vue'
import CatalogView from '../views/CatalogView.vue'
import JobsView from '../views/JobsView.vue'
import ReposView from '../views/ReposView.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'home', component: HomeView },
    { path: '/search', name: 'search', component: SearchView },
    { path: '/installed', name: 'installed', component: InstalledView },
    { path: '/catalog', name: 'catalog', component: CatalogView },
    { path: '/jobs', name: 'jobs', component: JobsView },
    { path: '/sources', name: 'sources', component: SourcesView },
    { path: '/repos', name: 'repos', component: ReposView },
    {
      path: '/package/:source/:ref',
      name: 'package',
      component: PackageView,
      props: (route) => ({
        source: route.params.source,
        pkgRef: route.params.ref
      })
    }
  ]
})
