<template>

  <div id='page'>


    <preload v-if="loading"></preload>

    <section id="main" v-else>
      <div class="title">{{ $t('navigation_bar')['settings'] }}</div>
      <div class="subtitle"></div>

      <div class='inputs'>

        <div class='input-col'>

          <div class='input-box'>
            <label>{{ $t('settings')['title'] }}</label>
            <input-group class='mrl-4'
            v-model="title"
            type="text"
            :label="$t('settings')['title']"
            ></input-group>
          </div>

          <div class='input-box'>
            <label>{{ $t('settings')['logo'] }}</label>
            <gallery :submit="getLogo" type="multiple" class="mrl-4" :picturesIdProp="logo"></gallery>
          </div>

        </div>

        <div class="input-col mrl-4">
          <div class='input-box'>
            <label>{{ $t('settings')['description'] }}</label>
            <input-group class='mrl-4'
            v-model="description"
            type="text"
            :label="$t('settings')['description']"
            ></input-group>
          </div>
        </div>
      </div>

      <div class='editors'>

        <label>{{ $t('settings')['welcome_message'] }}</label>
        <ckeditor v-model="welcome_message"></ckeditor>

        <label>{{ $t('settings')['email_message'] }}</label>
        <ckeditor v-model="email_message" :config="editorConfig"></ckeditor>

      </div>

      <div class='buttons'>
        <button-component :text="$t('public')['submit']" type="auth" :preload='btnLoading'
        @click.native="submit()"></button-component>
        <button-component :text="$t('public')['cancel']" type="white" @click.native="$router.back()"></button-component>
      </div>

    </section>

  </div>

</template>

<script>

  import inputGroup from '~/components/Input.vue'
  import buttonComponent from '~/components/Button.vue'
  import alert from '~/components/Alert.vue'
  import preload from '~/components/Preload.vue'
  import gallery from '~/components/Gallery.vue'



  export default {

    layout: 'default',
    components: {
      'input-group': inputGroup,
      'button-component': buttonComponent,
      'alert': alert,
      'preload': preload,
      'gallery': gallery,

    },

    data() {

      return {

        description:"",
        email_message:"",
        logo:[],
        title:"",
        welcome_message:"",

        editorConfig: {
          contentsLangDirection: 'rtl',
        },

        loading: false,
        btnLoading: false,

      }
    },

    methods: {

      buildPage: async function () {
        this.loading = true;
        try {
          let config = {headers: {Authorization: `Bearer ${this.$store.state.user.token}`}};
          const response = await this.$axios.get('/v1/settings',config);
          this.description = response.data.setting.description;
          this.welcome_message = response.data.setting.welcome_message;
          this.email_message = response.data.setting.email_message;
          this.title = response.data.setting.title;
          this.logo[0] = response.data.setting.logo;

        } catch (e) {
          this.$snotify.error(this.$t("alerts")["error"]);
          this.$snotify.error(e.response.data.error);
        }
        this.loading = false;
      },

      getLogo(id) {
        this.logo = id;
      },

      submit: async function () {

        this.btnLoading = true;

        try {
          let config = {headers: {Authorization: `Bearer ${this.$store.state.user.token}`}};

          let data = {
            title: this.title,
            description: this.description,
            welcome_message: this.welcome_message,
            email_message: this.email_message,
            logo: this.logo[0],
          };


          const respond = await this.$axios.$put('/v1/settings', data, config);
          this.$snotify.success(this.$t("alerts")["success"]);
          this.$router.push({
            path: '/'
          });


        } catch (e) {
          this.$snotify.error(this.$t("alerts")["error"]);
          this.$snotify.error(e.response.data.error);
        }


        this.btnLoading = false;

      },

    },


    mounted(){
      this.buildPage();
    }


  }
</script>


<style lang="scss">

  @import "assets/style/_style";

</style>
