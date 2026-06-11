<template>
  <div id="page">
    <preload v-if="loading"></preload>

    <section id="main" v-else>
      <!-- <div class="title">{{ $t('roles')['addTitle'] }}</div>
      <div class='subtitle'>{{ $t('roles')['subtitle'] }}</div> -->

      <div class="inputs">
        <div class="input-col">
          <div class="input-box">
            <label>{{ $t("inputs")["name"] }}</label>
            <input-group
              class="mrl-4"
              v-model="name"
              type="text"
              :label="$t('inputs')['name']"
            ></input-group>
          </div>

          <div class="input-box">
            <label>{{ $t("roles")["permissions"] }}</label>

            <label class="radio-container mrl-4">
              <input type="checkbox" name="radio" ref="super" />
              <span class="checkmark"></span>
              {{ $t("roles")["admin"] }}
            </label>
          </div>
          <!-- end of input-col -->
        </div>
      </div>
      <div class="links">
        <div class="link-item">
          <div class="path">{{ $t("users")["selectAll"] }}</div>
          <div class="checks-item">
            <input
              class="access-checkbox"
              type="checkbox"
              v-model="selectAll"
            />
            <span class="selectedItem ml-4" @click.self="selectAll = false">{{
              $t("users")["removeAll"]
            }}</span>
          </div>
        </div>
        <hr />
        <!--  -->
        <div class="link-item" v-for="item in links" :key="item.name">
          <span class="path">{{ item.path }}</span>
          <div class="checks-item">
            <input
              class="access-checkbox"
              type="checkbox"
              v-model="actions"
              :value="item.name"
            />
            <span class="selectedItem ml-4">{{ item.name }}</span>
          </div>
        </div>
      </div>
      <div class="buttons">
        <button-component
          :text="$t('public')['add']"
          type="auth"
          :preload="btnLoading"
          @click.native="submit()"
        ></button-component>
        <button-component
          :text="$t('public')['cancel']"
          type="white"
          @click.native="$router.back()"
        ></button-component>
      </div>
    </section>
  </div>
</template>

<script>
import inputGroup from "~/components/Input.vue";
import buttonComponent from "~/components/Button.vue";
import alert from "~/components/Alert.vue";
import preload from "~/components/Preload.vue";

export default {
  layout: "default",
  components: {
    "input-group": inputGroup,
    "button-component": buttonComponent,
    alert: alert,
    preload: preload,
  },

  data() {
    return {
      name: "",
      super: false,

      loading: false,
      btnLoading: false,
      links: [],
      actions: [],
      selectAll: false,


    };
  },

  methods: {
    buildPage: async function () {},

    submit: async function () {
      this.btnLoading = true;

      let data = new FormData();
      data.append("name", this.name);
      data.append("super", this.$refs.super.checked);
      data.append("actions", this.actions);

      let config = {
        headers: { Authorization: `Bearer ${this.$store.state.user.token}` },
      };

      try {
        const respond = await this.$axios.$post("/v1/roles", data, config);
        this.$snotify.success(this.$t("alerts")["success"]);
        this.$router.push({ path: "/roles" });
      } catch (e) {
        this.$snotify.error(this.$t("alerts")["error"]);
        this.$snotify.error(e.response.data.error);
      }
      this.btnLoading = false;
    },
  },
  watch: {
    selectAll(val) {
      if (val) {
        this.actions = this.links.map((e) => e.name);
        return;
      }
      this.actions = [];
    },
    actions(val) {
      if (val.length == this.links.length) this.selectAll = true;
    },
  },
  computed: {
    langIsFa() {
      return this.$i18n.locale == "fa";
    },
  },
  mounted() {
    this.buildPage();
    this.$router.options.routes.forEach((route) => {
      this.links.push({
        name: route.name,
        path: route.path,
      });
    });
  },
};
</script>


<style lang="scss">
@import "assets/style/_style";
.links {
  display: flex;
  flex-direction: column;
  flex-wrap: wrap;
  display: flex;
  min-height: 90vh;
  padding-right: 10%;
  direction: ltr !important;
  color: var(--color-text-primary);
  margin: 4% 0;
}
.path {
}
.link-item {
  width: 70%;
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin: 0.5% 0;
}
.checks-item {
  width: 50%;
}
.selectedItem {
  position: relative;
  opacity: 0;
  transform: translateX(100%) scale(0);
  transition: transform 0.5s, opacity 0.3s;
  display: inline-block;
}
input[type="checkbox"]:checked:before {
  background-color: #b17f4a;
  border-color: #b17f4a;
}
.access-checkbox[type="checkbox"]:checked + span {
  opacity: 1;
  transform: translateX(0%) scale(1);
}
@media only screen and (max-width: 1300px) {
  .link-item {
    width: 100%;
  }
}
hr {
  background-color: #b17f4a;
  border-color: #b17f4a;
  margin-bottom: 4px;
}
</style>
