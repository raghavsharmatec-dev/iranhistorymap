import Vue from "vue";
Vue.mixin({
    data() {
        return {
            userSuper: false,
            sort: "-created",
        }
    },
    computed: {
        langIsFa() {
            return this.$i18n.locale == "fa";
        },
        userRole() {
            return this.$store.getters.getRole;
        }
    },
    methods: {
        changeSort: function(sort, lanSens = false) {
            if (this.sort == "-" + sort || this.sort == "-" + sort + "_eng") {
                this.sort = "";
                this.getData();
                return;
            }
            if (this.sort === sort || this.sort === sort + "_eng") {
                this.sort = "-" + sort;
            } else {
                this.sort = sort;
            }
            if (lanSens && !this.langIsFa) {
                this.sort = this.sort + "_eng";
            }
            this.getData();
        },
        deleteSelected: async function(url) {
            if (!this.selected.length) {
                this.$snotify.error(this.$t("public")["noSelected"]);
            }

            this.showAlert = false;
            this.loading2 = true;
            for (let id of this.selected) {
                try {
                    await this.$axios.delete(`/v1/${url}/` + id, {
                        params: {},
                        headers: {
                            Authorization: `Bearer ${this.$store.state.user.token}`,
                        },
                    });
                } catch (e) {
                    this.$snotify.error(this.$t("alerts")["error"]);
                    this.$snotify.error(e.response.data.error);
                }
            }
            this.getData();
            this.loading2 = false;
        },
        unCheck: function() {
            let checkboxes = document.querySelectorAll(".chbx");
            for (let item of checkboxes) {
                item.checked = false;
            }
            this.selected = [];
        },
        selectItem: function(id) {
            let flag = true;
            for (let i = 0; i < this.selected.length; i++) {
                if (this.selected[i] === id) {
                    this.selected.splice(i, 1);
                    flag = 0;
                }
            }
            if (flag) {
                this.selected.push(id)
            }
        },
        openLogs(element) {
            console.log(element.target.classList, "in mixin");
            const target = element.target;
            target.classList.toggle("active");
            var panel = target.nextElementSibling;
            if (panel.style.maxHeight) {
                panel.style.maxHeight = null;
            } else {
                panel.style.maxHeight = panel.scrollHeight + "px";
            }
        }
    },
    updated() {
        this.userSuper = this.$store.getters.userIsAdmin;
    }
})