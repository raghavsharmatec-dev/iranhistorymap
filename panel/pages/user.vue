<template>
  <div id='page'>
    <p v-html=' $t("user")["message"]' class="alert-message error-text">
    </p>
  </div>
</template>

<script>
export default {
  mounted() {
    //this.$router.push('/events')
  }
}
</script>

<style>
.alert-message {
  text-align: center;
}
</style>
