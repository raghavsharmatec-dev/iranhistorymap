<template>
  <div class="modal-container" :class="{ open: showModal, close: !showModal }">
    <div class="modal-container-content">
      <span class="closeButton" @click="closeLogin">&#9746;</span>
      <div class="header"><h1>Register</h1></div>
      <div class="inputs">
        <div class="email-input input-container">
          <input
            type="text"
            class="form-control"
            placeholder="Firstname"
            v-model="firstname"
            @keypress.enter="register"
          />
        </div>
        <div class="email-input input-container">
          <input
            type="text"
            class="form-control"
            placeholder="Lastname"
            v-model="lastname"
            @keypress.enter="register"
          />
        </div>
        <div class="email-input input-container">
          <input
            type="text"
            class="form-control"
            placeholder="Email"
            v-model="email"
            @keypress.enter="register"
          />
        </div>
        <div
          class="password-input input-container"
          :class="{
            error: !checkConfirmPassword && !passwordsFocus && !firstFocus,
          }"
        >
          <input
            :type="showPassword ? 'text' : 'password'"
            class="form-control"
            placeholder="Password"
            v-model="password"
            @keypress.enter="register"
            @blur="setFocusState(false)"
            @focus="setFocusState(true)"
          />
          <i @click="triggerShowPassword" :class="{ show: !showPassword }"
            >&#128065;</i
          >
        </div>
        <div
          class="password-input input-container"
          :class="{
            error: !checkConfirmPassword && !passwordsFocus && !firstFocus,
          }"
        >
          <input
            :type="showConfirmPassword ? 'text' : 'password'"
            class="form-control"
            placeholder="Confirm Password"
            v-model="confirmPassword"
            @keypress.enter="register"
            @blur="setFocusState(false)"
            @focus="setFocusState(true)"
          />
          <i
            @click="triggerShowConfirmPassword"
            :class="{ show: !showConfirmPassword }"
            >&#128065;</i
          >
        </div>
        <span v-if="!checkConfirmPassword && !passwordsFocus && !firstFocus"
          >Password Not Match !</span
        >
      </div>

      <button type="button" @click="register">
        Send
      </button>
    </div>
  </div>
</template>

<script>
export default {
  props: {
    showModal: {
      type: Boolean,
      default: false,
    },
  },
  data() {
    return {
      showPassword: false,
      showConfirmPassword: false,
      firstname: "",
      lastname: "",
      email: "",
      password: "",
      confirmPassword: "",
      passwordsFocus: false,
      firstFocus: true,
    };
  },
  computed: {
    checkConfirmPassword() {
      return this.password == this.confirmPassword && this.password != "";
    },
  },
  methods: {
    setFocusState(val) {
      if (this.firstFocus) this.firstFocus = false;
      this.passwordsFocus = val;
    },
    triggerShowPassword() {
      this.showPassword = !this.showPassword;
    },
    triggerShowConfirmPassword() {
      this.showConfirmPassword = !this.showConfirmPassword;
    },
    closeLogin() {
      this.$emit("showLoginModal", true);
    },
    async register() {
      // return
      if (!this.checkConfirmPassword) {
        this.$snotify.error("Please Enter True Password!");
        return;
      }
      try {
        const response = await this.$axios.post(
          "/v1/auth/register",
          {
            firstname: this.firstname,
            lastname: this.lastname,
            email: this.email,
            password: this.password,
            repeat_password: this.confirmPassword,
          }
        );
        this.$store.dispatch("setToken", response.data.token);
        
        this.$snotify.success("Welcome");
        this.closeLogin();
      } catch (e) {
        this.$snotify.error("Email or password is incorrect");
        // alert(e);
      }
    },
  },
};
</script>

<style lang="scss">
.modal-container {
  position: fixed;
  top: 0;
  left: 0;
  width: 100vw;
  height: 100vh;
  background-color: #000000d6;
  z-index: 444444;
  transition: 0.5s;
  overflow: auto;
  &.open {
    opacity: 1;
  }
  &.close {
    opacity: 0;
    z-index: -555555;
  }
  & .closeButton {
    position: absolute;
    font-size: 45px;
    top: -10px;
    right: 4px;
    cursor: pointer;
    @media (max-width: 505px) {
      cursor: none;
    }
  }
  & .modal-container-content {
    position: relative;
    width: 500px;
    height: auto;
    display: inline-block;
    background-color: #1f1d1d;
    left: 50%;
    transform: translate(-50%, -50%);
    transition: 0.5s;
    border-radius: 5px;
    padding: 0 20px;
    @media (max-width: 505px) {
      width: 90vw;
      transform: unset;
      left: 5vw;
      top: unset;
      & * {
        cursor: none;
      }
    }
  }
  &.open {
    & .modal-container-content {
      top: 50%;
      opacity: 1;
      @media (max-width: 505px) {
        width: 90vw;
        transform: unset;
        left: 5vw;
        top: unset;
        & * {
          cursor: none;
        }
      }
    }
  }
  &.close {
    & .modal-container-content {
      top: -50%;
      opacity: 0;
    }
  }
  & .header {
    padding: 20px 0px;

    & h1 {
      text-align: center;
      margin: 10px auto;
      font-size: 30px;
    }
  }

  .inputs {
    & input {
      display: flex;
      //   justify-content: center;
      width: 100%;
      height: 100%;
      background-color: transparent;
      border: 0;
      outline: 0;
      color: white;
      padding: 0px 10px;
      font-size: 14px;
    }
    & .input-container {
      display: flex;
      height: 70px;
      background-color: #333;
      margin: 24px auto;
      padding: 0 10px;
      border-radius: 4px;

      &.error {
        border: 1px solid red;
        margin-bottom: 2px;
      }
    }
    & .password-input {
      & i {
        font-size: 40px;
        position: relative;
        display: flex;
        justify-content: center;
        align-items: center;
        cursor: pointer;
        user-select: none;
        &::after {
          content: "";
          position: absolute;
          height: 100%;
          width: 100%;
          background-color: transparent;
          transform: rotate(20deg);
          left: 2px;
          top: 52%;
          height: 5%;
          transition: 0.5s;
          user-select: none;
        }
        &.show::after {
          content: "";
          position: absolute;
          height: 100%;
          width: 100%;
          background-color: #333;
          transform: rotate(20deg);
          left: 2px;
          top: 52%;
          height: 5%;
          transition: 0.5s;
          user-select: none;
        }
      }
    }
  }
  button {
    height: 50px;
    width: 100%;
    border-radius: 6px;
    margin-top: 10px;
    display: flex;
    align-items: center;
    justify-content: center;
    outline: none !important;
    border: none;
    font-size: 17px;
    cursor: pointer;
    position: relative;
    z-index: 10;
    margin-bottom: 87px;
    background-color: #27ae60;
    color: white;
  }
}
</style>