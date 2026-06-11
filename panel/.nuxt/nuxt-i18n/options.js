import localee1e5f81e from '../..\\lang\\locales\\fa-IR.json'
import localec28654ec from '../..\\lang\\locales\\en-US.json'

export const Constants = {
  COMPONENT_OPTIONS_KEY: "nuxtI18n",
  STRATEGIES: {"PREFIX":"prefix","PREFIX_EXCEPT_DEFAULT":"prefix_except_default","PREFIX_AND_DEFAULT":"prefix_and_default","NO_PREFIX":"no_prefix"},
}
export const nuxtOptions = {
  isUniversalMode: false,
  trailingSlash: undefined,
}
export const options = {
  vueI18n: {"locale":"fa","fallbackLocale":"fa"},
  vueI18nLoader: false,
  locales: [{"code":"en","name":"English","file":"en-US.json","iso":"en-US"},{"code":"fa","name":"Persian","file":"fa-IR.json","iso":"fa-ir"}],
  defaultLocale: "fa",
  defaultDirection: "ltr",
  routesNameSeparator: "___",
  defaultLocaleRouteNameSuffix: "default",
  strategy: "no_prefix",
  lazy: false,
  langDir: "D:\\app\\My Project\\LocationAllProjects\\freeLanser\\zolfaghary(vision)\\irangozar\\panel\\lang\\locales",
  rootRedirect: null,
  detectBrowserLanguage: {"alwaysRedirect":false,"cookieCrossOrigin":false,"cookieDomain":null,"cookieKey":"i18n_redirected","cookieSecure":false,"fallbackLocale":"","onlyOnNoPrefix":false,"onlyOnRoot":false,"useCookie":true},
  differentDomains: false,
  seo: false,
  baseUrl: "/",
  vuex: {"moduleName":"i18n","syncLocale":false,"syncMessages":false,"syncRouteParams":true},
  parsePages: true,
  pages: {},
  skipSettingLocaleOnNavigate: false,
  beforeLanguageSwitch: () => null,
  onBeforeLanguageSwitch: () => {},
  onLanguageSwitched: () => null,
  normalizedLocales: [{"code":"en","name":"English","file":"en-US.json","iso":"en-US"},{"code":"fa","name":"Persian","file":"fa-IR.json","iso":"fa-ir"}],
  localeCodes: ["en","fa"],
}

export const localeMessages = {
  'fa-IR.json': () => Promise.resolve(localee1e5f81e),
  'en-US.json': () => Promise.resolve(localec28654ec),
}
