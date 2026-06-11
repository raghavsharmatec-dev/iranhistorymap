<template>
  <div id="page">
    <preload v-if="loading"></preload>

    <section id="main" v-else>
      <!-- <div class="title">{{ $t('tags')['editTitle'] }}</div>
      <div class='subtitle'>{{ $t('tags')['subtitle'] }}</div> -->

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
            <label>{{ $t("inputs")["name_eng"] }}</label>
            <input-group
              class="mrl-4"
              v-model="name_eng"
              type="text"
              :label="$t('inputs')['name_eng']"
            ></input-group>
          </div>

          <div class="input-box">
            <label>{{ $t("inputs")["parent"] }}</label>
            <input-group
              class="mrl-4"
              type="dropdown2"
              :items="parents"
              fnLabel="name"
              enLabel="name_eng"
              selector="id"
              @selectorValue="changeParent"
              v-model="parentText"
              :label="$t('inputs')['parent']"
            >
            </input-group>
          </div>

          <!-- end of input-col -->
        </div>
      </div>

      <div class="buttons">
        <button-component
          :text="$t('public')['edit']"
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
      name_eng: "",
      tags: "",
      ID: "",
      loading: false,
      btnLoading: false,

      parents: "",
      parentText: "",
      parent_id: "",
    };
  },

  methods: {
    buildPage: async function () {
      this.loading = true;
      try {
        const response = await this.$axios.get("/v1/tags");
        this.parents = response.data.tags;
        console.log(this.parents,"dadaw")
        this.parents.splice(0, 0, {
          id: "",
          name: "",
          name_eng: "",
        });

        // get this one
        const thisRes = await this.$axios.get("/v1/tags/" + this.ID);
        this.name = thisRes.data.tag.name;
        this.name_eng = thisRes.data.tag.name_eng;
        this.parentText = thisRes.data.tag.parent.name;
      } catch (e) {
        this.$snotify.error(this.$t("alerts")["error"]);
        this.$snotify.error(e.response.data.error);
      }
      this.loading = false;
    },

    submit: async function () {
      this.btnLoading = true;

      let data = {
        name: this.name,
        name_eng: this.name_eng,
        parent: this.parent_id,
      };

      let config = {
        headers: { Authorization: `Bearer ${this.$store.state.user.token}` },
      };

      try {
        const respond = await this.$axios.$put(
          "/v1/tags/" + this.ID,
          data,
          config
        );
        this.$snotify.success(this.$t("alerts")["success"]);
        this.$router.push({ path: "/tags" });
      } catch (e) {
        this.$snotify.error(this.$t("alerts")["error"]);
        this.$snotify.error(e.response.data.error);
      }
      this.btnLoading = false;
    },

    changeParent(id) {
      this.parent_id = id;
    },
  },
  watch: {
    parentText(val){
      console.log(val,"aaaa")
    }
  },
  mounted() {
    this.ID = this.$route.params.id;
    this.buildPage();
  },
};
</script>


<style lang="scss">
@import "assets/style/_style";
</style>
