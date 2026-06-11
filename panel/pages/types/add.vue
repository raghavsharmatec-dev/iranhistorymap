<template>

  <div id='page'>

    <preload v-if="loading"></preload>

    <section id="main" v-else>
      <!-- <div class="title">{{ $t('types')['addTitle'] }}</div>
      <div class='subtitle'>{{ $t('types')['subtitle'] }}</div> -->

      <div class='inputs'>

        <div class='input-col'>

          <div class='input-box'>
            <label>{{ $t('inputs')['parent'] }}</label>
            <input-group class='mrl-4'
                         type="dropdown2"
                         :items="types"
                         fnLabel="name"
                         enLabel="name_eng"
                         selector="id"
                         @selectorValue=changeType
                         v-model=typeText
                         :label="$t('inputs')['parent']"
            >
            </input-group>

          </div>

          <div class='input-box'>
            <label>{{ $t('inputs')['name_eng'] }}</label>
            <input-group class='mrl-4 en'
                         v-model="name_eng"
                         type="text"
                         :label="$t('inputs')['name_eng']"
            ></input-group>
          </div>

          <div class='input-box'>
            <label>{{ $t('inputs')['name'] }}</label>
            <input-group class='mrl-4'
                         v-model="name"
                         type="text"
                         :label="$t('inputs')['name']"
            ></input-group>
          </div>


          <div class='input-box'>
            <label>{{ $t('public')['faDescription'] }}</label>
            <input-group class='mrl-4 en'
                         v-model="faDescription"
                         type="text"
                         :label="$t('inputs')['faDescription']"
            ></input-group>
          </div>

          <div class='input-box'>
            <label>{{ $t('public')['enDescription'] }}</label>
            <input-group class='mrl-4 en'
                         v-model="enDescription"
                         type="text"
                         :label="$t('inputs')['enDescription']"
            ></input-group>
          </div>

          <div class='input-box'>
            <label>{{ $t('public')['icon'] }}</label>
            <gallery :submit="getIcon" :isUrl="true" type="single" class="mrl-4"></gallery>
          </div>

          <div class='input-box'>
            <label>{{ $t('public')['iconDark'] }}</label>
            <gallery :submit="getIconDark" :isUrl="true" type="single" class="mrl-4"></gallery>
          </div>

        </div>

        <div class="input-col mrl-4">
          <div class='input-box'>
            <label>{{ $t('public')['textColor'] }}</label>
            <input-group class='mrl-4 en'
                         v-model="textColor"
                         type="color"
            ></input-group>
          </div>

          <div class='input-box'>
            <label>{{ $t('public')['darkTextColor'] }}</label>
            <input-group class='mrl-4 en'
                         v-model="darkTextColor"
                         type="color"
            ></input-group>
          </div>

          <div class='input-box'>
            <label>{{ $t('public')['backgroundColor'] }}</label>
            <input-group class='mrl-4 en'
                         v-model="backgroundColor"
                         type="color"
            ></input-group>
          </div>

          <div class='input-box'>
            <label>{{ $t('public')['darkBackgroundColor'] }}</label>
            <input-group class='mrl-4 en'
                         v-model="darkBackgroundColor"
                         type="color"
            ></input-group>
          </div>

        </div>


      </div>

      <div class='buttons'>
        <button-component :text="$t('public')['add']" type="auth" :preload='btnLoading'
                          @click.native="submit()"></button-component>
        <button-component :text="$t('public')['cancel']" type="white" @click.native="$router.back()"></button-component>
      </div>

    </section>

  </div>

</template>

<script>

import inputGroup from '~/components/Input.vue'
import buttonComponent from '~/components/Button.vue'
import preload from '~/components/Preload.vue'
import gallery from '~/components/Gallery.vue'

export default {

  layout: 'default',
  components: {
    'input-group': inputGroup,
    'button-component': buttonComponent,
    'preload': preload,
    'gallery': gallery,
  },

  data() {

    return {

      parentText: '',
      parentID: '',

      name: '',
      name_eng: '',

      faDescription: "",
      enDescription: "",

      icon: "",
      iconDark: "",
      iconUrl: "",
      iconDarkUrl: "",

      textColor: "",
      darkTextColor: "",
      backgroundColor: "",
      darkBackgroundColor: "",

      types: '',
      typeText: '',
      parent: '',

      loading: false,
      btnLoading: false,
    }
  },

  methods: {

    buildPage: async function () {
      this.loading = true;
      try {
        const response = await this.$axios.get('/v1/etypes');
        this.types = response.data.etypes;

      } catch (e) {
        this.$snotify.error(this.$t("alerts")["error"]);
        this.$snotify.error(e.response.data.error);
      }
      this.loading = false;
    },

    submit: async function () {
      this.btnLoading = true;

      let data = {
        'parent': this.parent,
        'name': this.name,
        'name_eng': this.name_eng,
        'description': this.faDescription,
        'description_eng': this.enDescription,
        'icon': this.iconUrl,
        'icon_dark': this.iconDarkUrl,
        'text_color': this.textColor,
        'text_color_dark': this.darkTextColor,
        'background_color': this.backgroundColor,
        'background_color_dark': this.darkBackgroundColor,
      }

      let config = {headers: {Authorization: `Bearer ${this.$store.state.user.token}`}};

      try {
        const respond = await this.$axios.$post('/v1/etypes', data, config);

        this.$snotify.success(this.$t("alerts")["success"]);
        this.$router.push({path: '/types'});

      } catch (e) {
        this.$snotify.error(this.$t("alerts")["error"]);
        this.$snotify.error(e.response.data.error);
      }
      this.btnLoading = false;
    },

    getIcon(url) {
      this.iconUrl = url;
    },

    getIconDark(url) {
      this.iconDarkUrl = url;
    },

    changeType(id) {
      this.parent = id;
    },


  },

  mounted() {
    this.buildPage();
  }

}
</script>


<style lang="scss">

@import "assets/style/_style";

</style>
