<template>

  <div id='profile'>

    <preload v-if="loading"></preload>

    <section id="main" v-else>
<!-- 

      <div class="title">{{ $t('profile')['title'] }}</div>
      <div class='subtitle'>{{ $t('profile')['subtitle'] }}</div> -->

      <div class='inputs'>

        <div class='input-col'>
          <div class='input-box'>
            <label>{{ $t('public')['fName'] }}</label>
            <input-group class='mrl-4'
                         v-model="fName"
                         type="text"
                         :label="$t('public')['fName']"
                         :error="fNameError"
            ></input-group>
          </div>

          <div class='input-box'>
            <label>{{ $t('public')['lName'] }}</label>
            <input-group class='mrl-4'
                         v-model="lName"
                         type="text"
                         :label="$t('public')['lName']"
                         :error="lNameError"
            ></input-group>
          </div>

          <div class='input-box'>
            <label>{{ $t('public')['email'] }}</label>
            <input-group class='mrl-4'
                         v-model="email"
                         type="text"
                         :label="$t('public')['email']"
                         :error="emailError"
            ></input-group>
          </div>

          <div class='input-box'>
            <label>{{ $t('public')['role'] }}</label>
            <input-group class='mrl-4'
                         type="dropdown2"
                         :items="roles"
                         fnLabel="name"
                         enLabel="name"
                         selector="id"
                         @selectorValue=changeRole
                         v-model=roleText
                         :label="$t('events')['role']"
            >
            </input-group>
          </div>


          <div class='input-box'>
            <label>{{ $t('public')['pic'] }}</label>
            <gallery :submit="getPicture" type="single" :picturesIdProp="thumbnail"></gallery>
          </div>
        </div>
      </div>

      <div class='buttons'>
        <button-component :text="$t('public')['edit']" type="auth" :preload='btnLoading'
                          @click.native="submit()"></button-component>
        <button-component :text="$t('public')['cancel']" type="white" :preload='loading'
                          @click.native="$router.back()"></button-component>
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
      userID: '',

      fName: '',
      fNameError: '',

      lName: '',
      lNameError: '',

      email: '',
      emailError: '',

      password: '',
      rePassword: '',
      passError: '',
      thumbnail: '',

      roles: '',
      roleText: '',
      role_id: '',

      loading: false,
      btnLoading: false,
    }
  },

  methods: {

    buildPage: async function () {
      this.loading = true;

      try {

        let config = {headers: {Authorization: `Bearer ${this.$store.state.user.token}`}};
        const roles = await this.$axios.get('/v1/roles', config);
        this.roles = roles.data.roles;

        const response = await this.$axios.get('/v1/users/' + this.userID, config);
        let user = response.data.user;
        this.fName = user.firstname;
        this.lName = user.lastname;
        this.email = user.email;
        this.thumbnail = user.thumbnail;
        this.role_id = user.role_id;
        this.roleText = user.role.name;


      } catch (e) {
        this.$snotify.error(this.$t("alerts")["error"]);
        this.$snotify.error(e.response.data.error);
      }
      this.loading = false;

    },


    getPicture(picturesId) {
      this.thumbnail = picturesId;
    },

    changeRole(id) {
      this.role_id = id;
    },


    submit: async function () {
      this.fNameError = this.validate('text', this.fName);
      this.lNameError = this.validate('text', this.lName);
      this.emailError = this.validate('email', this.email);

      if (!this.emailError && !this.fNameError && !this.lNameError) {
        this.btnLoading = true;
        try {
          let data = {
            'role_id': this.role_id,
            'firstname': this.fName,
            'lastname': this.lName,
            'email': this.email,
            'thumbnail': this.thumbnail[0],
          };

          let config = {headers: {Authorization: `Bearer ${this.$store.state.user.token}`}};

          const respond = await this.$axios.$put('/v1/users/' + this.userID, data, config);

          respond['token'] = this.$store.state.user.token;
          this.$store.commit('login', respond);
          this.$snotify.success(this.$t("alerts")["success"]);

          this.$router.push('/users')

        } catch (e) {
          this.$snotify.error(this.$t("alerts")["error"]);
          this.$snotify.error(e.response.data.error);
        }
        this.btnLoading = false;
      }


    },

  },

  mounted() {
    this.userID = this.$route.params.id;
    this.buildPage();
  },

  watch: {
    fName() {
      this.fNameError = this.validate('text', this.fName);
    },

    lName() {
      this.lNameError = this.validate('text', this.lName);
    },

    email() {
      this.emailError = this.validate('email', this.email);
    },

    password() {
      if (this.password) {
        if (this.password === this.rePassword) {
          this.passError = '';
        } else {
          this.passError = this.$t('inputError')['password'];
        }
      } else {
        this.passError = '';
      }
    },
    rePassword() {
      if (this.password) {
        if (this.password === this.rePassword) {
          this.passError = '';
        } else {
          this.passError = this.$t('inputError')['password'];
        }
      } else {
        this.passError = '';
      }
    },
  }

}
</script>

<style lang="scss" scoped>

@import "assets/style/_style";


</style>
