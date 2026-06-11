<template>
  <div id="auth" class="dark" :class="langIsFa">
    <div class="introduction">
      <div class="title"></div>
      <div class="bottom-image"><img src="~/assets/img/svg/login.svg" /></div>
    </div>

    <div class="form-box">
      <div class="form">
        <div class="title">{{ $t("signup")["title"] }}</div>
        <input-group
          v-model="fName"
          type="text"
          :label="$t('public')['fName']"
          :error="fNameError"
        ></input-group>
        <input-group
          v-model="lName"
          type="text"
          :label="$t('public')['lName']"
          :error="lNameError"
        ></input-group>
        <input-group
          v-model="email"
          type="text"
          :label="$t('public')['email']"
          :error="emailError"
        ></input-group>
        <input-group
          v-model="password"
          type="password"
          :label="$t('public')['password']"
          :error="passwordError"
        ></input-group>
        <input-group
          v-model="rePassword"
          type="password"
          :label="$t('public')['rePassword']"
          :error="passwordError"
        ></input-group>

        <button-component
          :text="$t('signup')['submit']"
          type="auth"
          :preload="btnLoading"
          @click.native="signup()"
        ></button-component>
      </div>
    </div>
  </div>
</template>

<script>
import inputGroup from "~/components/Input.vue";
import buttonComponent from "~/components/Button.vue";

export default {
  layout: "auth",
  components: {
    "input-group": inputGroup,
    "button-component": buttonComponent,
  },

  data() {
    return {
      fName: "",
      fNameError: "",

      lName: "",
      lNameError: "",

      email: "",
      emailError: "",

      password: "",
      rePassword: "",

      passwordError: "",

      loading: false,
      btnLoading: false,
    };
  },

  methods: {
    signup: async function () {
      // check inputs
      this.fNameError = this.validate("text", this.fName);
      this.lNameError = this.validate("text", this.lName);
      this.emailError = this.validate("email", this.email);
      this.passwordError = this.validate("text", this.password);
      // if there is no error
      if (
        !this.fNameError &&
        !this.lNameError &&
        !this.emailError &&
        !this.passwordError
      ) {
        this.btnLoading = true;

        // add data to form data
        let formData = new FormData();
        formData.append("firstname", this.fName);
        formData.append("lastname", this.lName);
        formData.append("email", this.email);
        formData.append("password", this.password);
        formData.append("repeat_password", this.rePassword);

        try {
          const response = await this.$axios.post(
            "/v1/auth/register",
            formData
          );
          this.$snotify.success(this.$t("alerts")["signup"]);
          this.$router.push({
            path: "/auth/login",
          });
        } catch (e) {
          this.$snotify.error(this.$t("alerts")["error"]);
          this.$snotify.error(e.response.data.error);
        }

        this.btnLoading = false;
      }
    },
  },
  computed: {
    langIsFa() {
      return this.$i18n.locale;
    },
  },

  watch: {
    fName() {
      this.fNameError = this.validate("text", this.fName);
    },

    lName() {
      this.lNameError = this.validate("text", this.lName);
    },

    email() {
      this.emailError = this.validate("email", this.email);
    },

    password() {
      if (this.password) {
        if (this.password === this.rePassword) {
          this.passwordError = "";
        } else {
          this.passwordError = this.$t("inputError")["password"];
        }
      } else {
        this.passwordError = this.$t("inputError")["empty"];
      }
    },
    rePassword() {
      if (this.password) {
        if (this.password == this.rePassword) {
          this.passwordError = "";
        } else {
          this.passwordError = this.$t("inputError")["password"];
        }
      } else {
        this.passwordError = this.$t("inputError")["empty"];
      }
    },
  },
};
</script>

<style lang="scss">
@import "~/assets/style/_style";
.en {
  #auth {
    input {
      direction: ltr;
    }
    .hide-password {
      right: 15px;
      left: unset;
    }
  }
}
.fa {
  #auth {
    input {
      direction: rtl;
    }
    .hide-password {
      left: 15px;
      right: unset;
    }
  }
}
#auth {
  width: 100%;
  height: 100vh;
  display: flex;
  background-color: var(--color-main-bg);
  overflow: hidden;

  .introduction {
    width: 400px;
    height: 100%;
    background-color: var(--color-header-bg);
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;

    position: relative;

    .title {
      color: var(--color-text-primary);
      font-size: 30px;
      font-weight: 500;
    }

    .text {
      padding: 20px 0px;
      padding-bottom: 50px;
      font-size: 16px;
      text-align: center;
      width: 300px;
    }

    .button {
      box-shadow: rgba(85, 85, 85, 0.08) 0px 3px 10px -2px,
        rgba(85, 85, 85, 0.06) 0px 2px 20px 0px,
        rgba(85, 85, 85, 0.03) 0px 1px 30px 0px;
      border-radius: 6px;
      font-size: 13px;
      padding: 10px 15px;
      cursor: pointer;
      transition: 0.3s all;

      &:hover {
        background-color: gray;
      }
    }

    .bottom-image {
      width: 100%;
      max-width: 400px;
      height: auto;

      img {
        width: 100%;
      }
    }
  }

  .form-box {
    flex-grow: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;

    .form {
      width: 480px;
      padding: 20px;
      color: var(--color-text-primary);
      text-align: center;
      input {
        direction: ltr;
      }
      .hide-password {
        right: 15px;
      }
      .title {
        font-size: 30px;
        padding-bottom: 10px;
      }

      .subtitle {
        font-size: 15px;
        font-weight: 300;
        padding-bottom: 30px;
      }
    }

    /* end of login form */

    .create-account {
      padding: 30px 0px;
      font-size: 16px;
      font-weight: 400;

      a {
        color: rgb(0, 150, 199);
      }
    }
  }
}

/* responsive */
@include respond("md") {
  #login-page {
    .introduction {
      width: 350px;
    }

    .form-box {
      .form {
        width: 400px;
      }
    }
  }
}

@include respond("sm") {
  #login-page {
    .introduction {
      display: none;
    }
  }
}

@include respond("xs") {
  #login-page {
    .introduction {
      display: none;
    }

    .form-box {
      .form {
        width: 95%;
      }
    }
  }
}
</style>
