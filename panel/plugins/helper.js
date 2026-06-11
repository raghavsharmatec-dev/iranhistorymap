import Vue from 'vue'
import moment from "moment-jalaali";
import fa from "moment/src/locale/fa";

moment.locale("fa", fa);
moment.loadPersian();

Vue.mixin({
  methods: {

    sleep: (ms) => {
      return new Promise(resolve => setTimeout(resolve, ms));
    },
    getBaseURL() {
      return 'http://dev.iranhistorymap.com/'
    },
    makeMediaURL: (url) => {
      return 'http://dev.iranhistorymap.com/' + url;
    },
    convertTime: (time, locale) => {
      if (locale === "fa") {
        let m = moment(time) // Parse a Jalaali date
        return (m.format("hh:mm:ss jYYYY/jM/jD "))
      } else {
        let m = moment(time);
        return m.format("YYYY/M/D hh:mm:ss")
      }


    },
    historyConvertTime: (time) => {
      let temp;
      if (time[0] === '-') {
        temp = time.slice(0, 11)
      } else {
        temp = time.slice(0, 10)
      }
      return temp
    },
    makePrice: (amount) => {
      amount = amount + '';
      amount = amount.replace(/(\d)(?=(\d\d\d)+(?!\d))/g, "$1,");
      return amount;
    },
    validate: function (type, value) {
      // validating inputs

      // regexes
      let priceRegex = /^(\d*([.,](?=\d{3}))?\d+)+((?!\2)[.,]\d\d)?$/g;
      let numberRegex = /[+-]?([0-9]*[.])?[0-9]+/g;


      // text inputs
      if (type == 'text') {
        if (!value) {
          return this.$t('inputError')['empty'];
        } else {
          return ''
        }
      }


      // price input
      if (type == 'price') {
        if (!priceRegex.test(value)) {
          //return this.$t('inputPriceError');
        } else {
          return '';
        }
      }

      // number input{
      if (type == 'number') {
        if (!numberRegex.test(value)) {
          return this.$t('inputTextError');
        } else {
          return '';
        }
      }

      // array
      if (type == 'array') {
        if (!value.length) {
          return this.$t('inputTextError');
        } else {
          return '';
        }
      }

      if (type == 'email') {
        let emailRe = /^(([^<>()[\]\.,;:\s@\"]+(\.[^<>()[\]\.,;:\s@\"]+)*)|(\".+\"))@(([^<>()[\]\.,;:\s@\"]+\.)+[^<>()[\]\.,;:\s@\"]{2,})$/i;

        if (!value.length || !emailRe.test(value)) {
          return this.$t('inputError')['email'];
        } else {
          return ''
        }
      }
    }

  },

  computed: {}
});
