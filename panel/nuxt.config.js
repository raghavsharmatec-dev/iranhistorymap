export default {
    // Disable server-side rendering (https://go.nuxtjs.dev/ssr-mode)
    ssr: false,

    // Global page headers (https://go.nuxtjs.dev/config-head)
    head: {
        title: 'Iran History Map',
        meta: [
            { charset: 'utf-8' },
            { name: 'viewport', content: '' },
            { hid: 'description', name: 'description', content: '' }
        ],
        link: [
            { rel: 'icon', type: 'image/x-icon', href: '/favicon.ico' }
        ]
    },

    // Global CSS (https://go.nuxtjs.dev/config-css)
    css: [],

    // Plugins to run before rendering page (https://go.nuxtjs.dev/config-plugins)
    plugins: [
        { src: '~/plugins/helper.js', ssr: false },
        { src: '~/plugins/snotify.js', ssr: false },
        { src: '~/plugins/datetime-picker.js', ssr: false },
        { src: '~/plugins/user-type.js', ssr: false },
    ],

    // Auto import components (https://go.nuxtjs.dev/config-components)
    components: true,

    // Modules for dev and build (recommended) (https://go.nuxtjs.dev/config-modules)
    buildModules: [],

    // Modules (https://go.nuxtjs.dev/config-modules)
    modules: [
        // https://go.nuxtjs.dev/axios
        '@nuxtjs/axios',
        // https://go.nuxtjs.dev/pwa
        '@nuxtjs/pwa', [
            'nuxt-i18n',
            {
                defaultLocale: 'fa',
                locales: [{
                        code: 'en',
                        name: 'English',
                        file: "en-US.json",
                        iso: "en-US"
                    },
                    {
                        code: 'fa',
                        name: 'Persian',
                        file: "fa-IR.json",
                        iso: "fa-ir"
                    }
                ],
                baseUrl: '/',
                strategy: 'no_prefix',
                langDir: './lang/locales/',
                defaultLocale: 'fa',
                vueI18n: {
                    locale: 'fa',
                    fallbackLocale: 'fa',
                },
            }
        ]


    ],

    // Axios module configuration (https://go.nuxtjs.dev/config-axios)
    axios: {
        baseURL: "http://dev.iranhistorymap.com/api"
    },

    // Build Configuration (https://go.nuxtjs.dev/config-build)
    build: {},

    server: {
        //host: '192.168.1.121',
        host: 'localhost',
        port: 3000
    },
}