<template>

  <div id='page'>

    <preload v-if="loading"></preload>

    <section id="main" v-else>
      <!-- <div class="title">{{ $t('comments')['addTitle'] }}</div>
      <div class='subtitle'>{{ $t('comments')['subtitle'] }}</div> -->

      <div class='inputs'>

        <div class='input-col'>

          <div class='input-box'>
            <label>{{ $t('table')['title'] }}</label>
            <input-group class='mrl-4'
                         v-model="title"
                         type="text"
                         :label="$t('table')['title']"
            ></input-group>
          </div>

        </div>
      </div>

      <div class='editors'>

        <label>{{ $t('comments')['description'] }}</label>
        <ckeditor v-model="description"></ckeditor>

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

      title: '',
      description: '',

      events:'',
      eventID:'',
      eventText:'',


      loading: false,
      btnLoading: false,
    }
  },

  methods: {

    buildPage: async function () {
      this.loading = true;
      try {
        const response = await this.$axios.get('/v1/events');
        this.events = response.data.event;

      } catch (e) {
        this.$snotify.error(this.$t("alerts")["error"]);
        this.$snotify.error(e.response.data.error);
      }
      this.loading = false;
    },

    submit: async function () {
      this.btnLoading = true;

      let data = new FormData();
      data.append('title', this.title);
      data.append('description', this.description);

      let config = {headers: {Authorization: `Bearer ${this.$store.state.user.token}`}};

      try {
        const respond = await this.$axios.$post('/v1/comments', data, config);
        this.$snotify.success(this.$t("alerts")["success"]);
        this.$router.push({path: '/comments'});

      } catch (e) {
        this.$snotify.error(this.$t("alerts")["error"]);
        this.$snotify.error(e.response.data.error);
      }
      this.btnLoading = false;
    },


    changeParent(id) {
      this.parent_id = id;
    }


  },

  mounted() {
    this.buildPage();
  }

}
</script>


<style lang="scss">

@import "assets/style/_style";

</style>
