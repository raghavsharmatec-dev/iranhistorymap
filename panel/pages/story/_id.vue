<template>

  <div id='page'>

    <preload v-if="loading"></preload>

    <section id="main" v-else>
      <!-- <div class="title">{{ $t('story')['editTitle'] }}</div>
      <div class='subtitle'>{{ $t('story')['subtitle'] }}</div> -->

      <div class='inputs'>

        <div class='input-col'>

          <div class='input-box'>
            <label>{{ $t('story')['title'] }}</label>
            <input-group class='mrl-4'
                         v-model="title"
                         type="text"
                         :label="$t('story')['title']"
            ></input-group>
          </div>

          <div class='input-box'>
            <label>{{ $t('story')['title_en'] }}</label>
            <input-group class='mrl-4'
                         v-model="title_en"
                         type="text"
                         :label="$t('story')['title_en']"
            ></input-group>
          </div>
        </div>

        <div class="input-col mrl-4">
          <div class='input-box'>
            <label>{{ $t('story')['description'] }}</label>
            <input-group class='mrl-4'
                         v-model="description"
                         type="text"
                         :label="$t('story')['description']"
            ></input-group>
          </div>

          <div class='input-box'>
            <label>{{ $t('story')['description_eng'] }}</label>
            <input-group class='mrl-4'
                         v-model="description_eng"
                         type="text"
                         :label="$t('story')['description_eng']"
            ></input-group>
          </div>
        </div>
      </div>

      <div class='buttons'>
        <button-component :text="$t('public')['edit']" type="auth" :preload='btnLoading'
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


export default {

  layout: 'default',
  components: {
    'input-group': inputGroup,
    'button-component': buttonComponent,
    'alert': alert,
    'preload': preload,
  },

  data() {

    return {

      title:'',
      title_en:'',
      description:'',
      description_eng:'',


      loading: false,
      btnLoading: false,
    }
  },

  methods: {

    buildPage: async function () {
      this.loading = true;
      let config = {headers: {Authorization: `Bearer ${this.$store.state.user.token}`}};
      const respond = await this.$axios.$get('/v1/stories/' + this.ID, config);
      this.title = respond.story.title;
      this.title_en = respond.story.title_eng;
      this.description = respond.story.description;
      this.description_eng = respond.story.description_eng;

      this.loading = false;
    },

    submit: async function () {
      this.btnLoading = true;

      let data = new FormData();
      data.append('title', this.title);
      data.append('title_en', this.title_en);
      data.append('description', this.description);
      data.append('description_eng', this.description_eng);


      let config = {headers: {Authorization: `Bearer ${this.$store.state.user.token}`}};

      try {
        const respond = await this.$axios.$put('/v1/stories/' + this.ID, data, config);
        this.$snotify.success(this.$t("alerts")["success"]);
        this.$router.push({path: '/story'});

      } catch (e) {
        this.$snotify.error(this.$t("alerts")["error"]);
        this.$snotify.error(e.response.data.error);
      }
      this.btnLoading = false;
    },



  },

  mounted() {
    this.ID = this.$route.params.id;
    this.buildPage();
  }

}
</script>


<style lang="scss">

@import "assets/style/_style";

</style>
