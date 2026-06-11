import Vue from 'vue'
import { wrapFunctional } from './utils'

const components = {
  CommentBox: () => import('../..\\components\\commentBox.vue' /* webpackChunkName: "components/comment-box" */).then(c => wrapFunctional(c.default || c)),
  FilterBox: () => import('../..\\components\\filterBox.vue' /* webpackChunkName: "components/filter-box" */).then(c => wrapFunctional(c.default || c)),
  IHMGrid: () => import('../..\\components\\IHM-Grid.vue' /* webpackChunkName: "components/i-h-m-grid" */).then(c => wrapFunctional(c.default || c)),
  Login: () => import('../..\\components\\login.vue' /* webpackChunkName: "components/login" */).then(c => wrapFunctional(c.default || c)),
  Logo: () => import('../..\\components\\Logo.vue' /* webpackChunkName: "components/logo" */).then(c => wrapFunctional(c.default || c)),
  SearchBox: () => import('../..\\components\\searchBox.vue' /* webpackChunkName: "components/search-box" */).then(c => wrapFunctional(c.default || c)),
  Signup: () => import('../..\\components\\signup.vue' /* webpackChunkName: "components/signup" */).then(c => wrapFunctional(c.default || c))
}

for (const name in components) {
  Vue.component(name, components[name])
  Vue.component('Lazy' + name, components[name])
}
