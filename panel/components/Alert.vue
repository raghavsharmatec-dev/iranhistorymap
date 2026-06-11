<template>

  <section id="alert">
    <div id='overlay' @click="close()"></div>

    <div class='alert' v-if="type==='delete'">
      <img src="~/assets/img/svg/warning.svg">
      <p>
        {{ title }}
      </p>
      <div class="button-group">
        <button @click="done()" class="error">{{ btnText2 }}</button>
        <button @click="close()" class="cancel">{{ $t("public")["cancel"]}}</button>
      </div>
    </div>

  </section>

</template>
<script>

import Button from "@/components/Button";
export default {
  components: {Button},
  props: {

    title: {
      type: String,
    },

    btnText: {
      type: String,
      default: ''
    },

    type: {
      type: String,
    },
    done: {
      type: Promise,
    },
    close: {
      type: Function,
    }

  },
  methods: {},
  computed: {
    btnText2: function () {
      if (!this.btnText) {
        return this.$t("public")["delete"]
      }
      else{
        return this.btnText
      }
    },
  },
  mounted() {

  }
}
</script>

<style lang="scss" scoped>

#alert {
  position: fixed;
  top: 0;
  right: 0;
  width: 100%;
  height: 100%;
  z-index: 300;
  display: flex;
  align-items: center;
  justify-content: center;


  #overlay {
    position: fixed;
    width: 100%;
    height: 100%;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.5);
    cursor: pointer;
    z-index: 200;
  }

  .alert {
    width: 600px;
    height: 400px;
    background-color: var(--color-main-bg);
    border-top: 10px solid #EB5757;
    border-radius: 6px;
    z-index: 300;
  }

  img {
    display: block;
    margin: auto;
    margin-top: 75px;
    width: 100px;
  }

  p {
    color: var(--color-text-primary);
    text-align: center;
    margin: 50px 0;
  }

  .button-group {
    text-align: center;

    button {
      background: var(--color-error);
      color: #E2E2E2;
      border: none;
      border-radius: 1px;
      padding: 10px 50px;
      cursor: pointer;
      &.cancel{
        background: var(--color-accent);
      }
    }
  }


}

</style>
