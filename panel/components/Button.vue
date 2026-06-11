<template>

  <button :class="{auth:type==='auth', loading:preload}">
    <span>{{ text }}</span>
     <!-- begin rect modal -->
     <div class="rect">
      <div class="rect1"></div>
      <div class="rect2"></div>
      <div class="rect3"></div>
      <div class="rect4"></div>
      <div class="rect5"></div>
     </div>
  </button>
</template>
<script>
  export default {
    props:{

      text:{
        type:String,
      },

      type:{
        type:String,
      },

      preload:{},
    }
  }
</script>

<style lang="scss" scoped>

  button{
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
    *{
      transition: 0.4s all;
    }
  }

  button.auth{
    color: #fff;
    background-color: var(--color-primary); 
  }

  button.loading{
    span{
      opacity: 0;
      visibility: hidden;
    }
    .rect{
      opacity: 1;
      visibility: visible;
    }
  }

  .rect {
   margin: 0px auto;
   width: 50px;
   height: 40px;
   text-align: center;
   font-size: 10px;
   position: absolute;
   opacity: 0;
   visibility: hidden;
  }
  
  .rect>div {
   background-color: #FFF;
   height: 100%;
   width: 6px;
   display: inline-block;
   animation: sk-stretchdelay 1.2s infinite ease-in-out;
  }
  
  .rect .rect2 {
   animation-delay: -1.1s;
  }
  
  .rect .rect3 {
   animation-delay: -1.0s;
  }
  
  .rect .rect4 {
   animation-delay: -0.9s;
  }
  
  .rect .rect5 {
   animation-delay: -0.8s;
  }
  
  @keyframes sk-stretchdelay {
   0%,
   40%,
   100% {
    transform: scaleY(0.4);
   }
   20% {
    transform: scaleY(1.0);
   }
  }
</style>
