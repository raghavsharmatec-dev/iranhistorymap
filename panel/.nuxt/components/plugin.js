import Vue from 'vue'
import { wrapFunctional } from './utils'

const components = {
  Alert: () => import('../..\\components\\Alert.vue' /* webpackChunkName: "components/alert" */).then(c => wrapFunctional(c.default || c)),
  Button: () => import('../..\\components\\Button.vue' /* webpackChunkName: "components/button" */).then(c => wrapFunctional(c.default || c)),
  CommentBox: () => import('../..\\components\\CommentBox.vue' /* webpackChunkName: "components/comment-box" */).then(c => wrapFunctional(c.default || c)),
  Gallery: () => import('../..\\components\\Gallery.vue' /* webpackChunkName: "components/gallery" */).then(c => wrapFunctional(c.default || c)),
  Input: () => import('../..\\components\\Input.vue' /* webpackChunkName: "components/input" */).then(c => wrapFunctional(c.default || c)),
  Logo: () => import('../..\\components\\Logo.vue' /* webpackChunkName: "components/logo" */).then(c => wrapFunctional(c.default || c)),
  Preload: () => import('../..\\components\\Preload.vue' /* webpackChunkName: "components/preload" */).then(c => wrapFunctional(c.default || c)),
  Table: () => import('../..\\components\\Table.vue' /* webpackChunkName: "components/table" */).then(c => wrapFunctional(c.default || c))
}

for (const name in components) {
  Vue.component(name, components[name])
  Vue.component('Lazy' + name, components[name])
}
