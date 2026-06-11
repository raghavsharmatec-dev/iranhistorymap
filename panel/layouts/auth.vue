<template>
  <div :class="langIsFa">
    <Nuxt />
    <vue-snotify></vue-snotify>
  </div>
</template>
<script>
export default {
  computed: {
    langIsFa() {
      return this.$i18n.locale;
    },
  },
};
</script>

<style>
</style>
