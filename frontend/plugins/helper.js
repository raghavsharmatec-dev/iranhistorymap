import Vue from 'vue'

Vue.mixin({
    data() {
        return {
            isDark: true,
        }
    },
    methods: {
        sleep: (ms) => {
            return new Promise(resolve => setTimeout(resolve, ms));
        },
        makeMediaURL: (url) => {
            return "http://new.iranshahrvision.com/" + url;
        },
        changeTheme() {
            this.isDark = !this.isDark;
            this.$store.commit("TOGGLE_THEME");
        }

    },
    watch: {
        isDark(val) {
            if (val == true) {
                document.body.classList.remove("light-theme");
                document.body.classList.add("dark-theme");
                localStorage.setItem('isDark', 1);
            } else {
                document.body.classList.add("light-theme");
                document.body.classList.remove("dark-theme");
                localStorage.setItem('isDark', 0);

            }
        }
    },

    computed: {
        themeIsDark() {
            return this.$store.getters.getThemeIsDark;
        }
    },
    beforeCreate() {
        if (localStorage.getItem('isDark') == '1') {
            this.isDark = true;
        } else {
            this.isDark = false;
        }

    }
});