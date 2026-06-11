<template>
  <div
    class="form-group"
    :class="{
      focused: isFocused,
      bordered: bordered,
      'form-error': error,
      'form-message': message,
      'form-group-code': type === 'code',
    }"
  >
    <template v-if="type === 'search'">
      <input
        type="text"
        class="input"
        :placeholder="$t('search')"
        :value="value"
        @focus="fucused"
        @blur="blured"
        :id="id"
        v-on:input="$emit('input', $event.target.value)"
      />
      <img class="search-img" src="~/assets/img/svg/search.svg" />
    </template>

    <template v-else-if="type === 'password'">
      <div class="hide-password" @click="toggleType()">
        <svg
          xmlns="http://www.w3.org/2000/svg"
          width="100%"
          height="100%"
          viewBox="0 0 20 13.555"
        >
          <path
            id="hide"
            class="hide-icon"
            d="M4.725 10.9a11.674 11.674 0 0 1-3.92-3.7 11.838 11.838 0 0 1 10-5.287 10.763 10.763 0 0 1 2.765.3l-.616.6a19.352 19.352 0 0 0-2.151-.15A11.122 11.122 0 0 0 1.726 7.2a10.813 10.813 0 0 0 3.539 3.17l-.539.529zm3-3.7a2.064 2.064 0 0 0 .076.679l.694-.679a2.15 2.15 0 0 1 .691-1.587 2.37 2.37 0 0 1 1.614-.681l.692-.679a2.177 2.177 0 0 0-.692-.075A3.055 3.055 0 0 0 7.726 7.2zm9.153-3.7l-.539.53a10.8 10.8 0 0 1 3.54 3.17 11.122 11.122 0 0 1-9.079 4.529 19.357 19.357 0 0 1-2.152-.15l-.616.6a10.74 10.74 0 0 0 2.771.3 11.841 11.841 0 0 0 10-5.287A11.727 11.727 0 0 0 16.879 3.5zm.069-3.08L3.9 13.23l.76.746L17.712 1.162 16.949.42zm-4.528 8.366a2.235 2.235 0 0 1-1.617.677l-.692.68a2.185 2.185 0 0 0 .692.075A3.057 3.057 0 0 0 13.88 7.2a2.072 2.072 0 0 0-.076-.68l-.692.68a2.168 2.168 0 0 1-.692 1.586z"
            transform="translate(-.805 -.42)"
          />
        </svg>
      </div>

      <input
        type="password"
        class="input"
        @focus="fucused"
        @blur="blured"
        :id="id"
        :value="value"
        ref="input"
        :placeholder="label"
        v-on:input="$emit('input', $event.target.value)"
      />

      <div class="error" v-if="error.length">{{ error }}</div>
    </template>

    <template v-else-if="type === 'tel'">
      <input
        type="tel"
        class="input phoneNumber"
        @focus="fucused"
        @blur="blured"
        @keydown="phoneNumberInput($event)"
        :placeholder="label"
        :id="id"
        :value="value"
        inputmode="numeric"
        maxlength="13"
        v-on:input="$emit('input', $event.target.value)"
      />
      <div class="error" v-if="error.length">{{ error }}</div>
    </template>

    <template v-else-if="type === 'tag'">
      <input
        type="text"
        class="input phoneNumber"
        @focus="fucused"
        @blur="blured"
        @keydown="addTag($event)"
        :placeholder="label"
        :id="id"
        v-model="tag"
      />
      <div class="add-tag-btn" @click="addTag('Enter')"><span>+</span></div>

      <div class="chipses">
        <div
          class="chips"
          v-for="(tag, index) in tags"
          @click="removeTag(index)"
        >
          {{ tag }}
        </div>
      </div>
      <div class="error" v-if="error.length">{{ error }}</div>
    </template>

    <template v-else-if="type === 'price'">
      <input
        type="tel"
        class="input phoneNumber"
        @focus="fucused"
        @blur="blured"
        @keydown="priceNumberInput($event)"
        :placeholder="label"
        :id="id"
        :value="value"
        inputmode="numeric"
        maxlength="15"
        v-on:input="$emit('input', $event.target.value)"
      />
      <div class="error" v-if="error.length">{{ error }}</div>
    </template>

    <template v-else-if="type === 'birthdate'">
      <input
        type="tel"
        class="input"
        @focus="fucused"
        @blur="blured"
        @keydown="birthdateInput($event)"
        :placeholder="label"
        :id="id"
        :value="value"
        inputmode="numeric"
        maxlength="10"
        v-on:input="$emit('input', $event.target.value)"
      />
      <div class="error" v-if="error.length">{{ error }}</div>
    </template>

    <template v-else-if="type === 'number'">
      <input
        type="number"
        class="input"
        @focus="fucused"
        @blur="blured"
        :placeholder="label"
        :id="id"
        :value="value"
        inputmode="numeric"
        maxlength="10"
        v-on:input="$emit('input', $event.target.value)"
      />
      <div class="error" v-if="error.length">{{ error }}</div>
    </template>

    <template v-else-if="type === 'textarea'">
      <textarea
        :placeholder="label"
        v-on:input="$emit('input', $event.target.value)"
        :value="value"
      ></textarea>
      <div class="error" v-if="error.length">{{ error }}</div>
    </template>

    <template v-else-if="type === 'dropdown'">
      <input
        type="text"
        class="input"
        @focus="fucused"
        v-click-outside="outSideClick"
        @blur="blured"
        :placeholder="label"
        @keydown="filterDropdown($event)"
        :id="id"
        :value="value"
        inputmode="numeric"
        maxlength="17"
        v-on:input="$emit('input', $event.target.value)"
      />
      <div class="error" v-if="error.length">{{ error }}</div>

      <div class="arrow" :class="{ active: showDropMenu }">
        <svg
          width="16"
          height="9"
          viewBox="0 0 16 9"
          fill="none"
          xmlns="http://www.w3.org/2000/svg"
        >
          <path
            d="M8 6.58579L14.2929 0.292893C14.6834 -0.0976311 15.3166 -0.0976311 15.7071 0.292893C16.0976 0.683418 16.0976 1.31658 15.7071 1.70711L8.70711 8.70711C8.31658 9.09763 7.68342 9.09763 7.29289 8.70711L0.292893 1.70711C-0.0976311 1.31658 -0.0976311 0.683418 0.292893 0.292893C0.683418 -0.0976311 1.31658 -0.0976311 1.70711 0.292893L8 6.58579Z"
            fill="#939393"
          />
        </svg>
      </div>

      <div class="dropdown" :class="{ active: showDropMenu }">
        <div
          class="option"
          v-for="(key, value) in dropdownMenu"
          @click="$emit('input', key)"
        >
          {{ key }}
        </div>
      </div>
    </template>

    <template v-else-if="type === 'dropdown2'">
      <input
        type="text"
        v-click-outside="outSideClick"
        class="input"
        @focus="fucused"
        @blur="blured"
        :placeholder="label"
        :id="id"
        :value="value"
        inputmode="numeric"
        maxlength="17"
        v-on:input="
          $emit('input', $event.target.value);
          filterDropdown2($event);
        "
      />
      <div class="error" v-if="error.length">{{ error }}</div>

      <div class="arrow" :class="{ active: showDropMenu }">
        <svg
          width="16"
          height="9"
          viewBox="0 0 16 9"
          fill="none"
          xmlns="http://www.w3.org/2000/svg"
        >
          <path
            d="M8 6.58579L14.2929 0.292893C14.6834 -0.0976311 15.3166 -0.0976311 15.7071 0.292893C16.0976 0.683418 16.0976 1.31658 15.7071 1.70711L8.70711 8.70711C8.31658 9.09763 7.68342 9.09763 7.29289 8.70711L0.292893 1.70711C-0.0976311 1.31658 -0.0976311 0.683418 0.292893 0.292893C0.683418 -0.0976311 1.31658 -0.0976311 1.70711 0.292893L8 6.58579Z"
            fill="#939393"
          />
        </svg>
      </div>

      <div class="dropdown2" :class="{ active: showDropMenu }">
        <div
          class="option"
          v-for="item in dropdownItems"
          @click="
            $emit(
              'input',
              $i18n.locale === 'fa' ? item[fnLabel] : item[enLabel]
            );
            $emit('selectorValue', item[selector]);
          "
        >
          <template v-if="$i18n.locale === 'fa'">
            {{ item[fnLabel] }}
          </template>
          <template v-else>
            {{ item[enLabel] }}
          </template>
        </div>
      </div>
    </template>

    <template v-else-if="type === 'code'">
      <input
        type="tel"
        ref="code1"
        class="code"
        v-model="code[0]"
        @keydown="codeDown($event, 1)"
        @input="codeInput()"
        maxlength="1"
      />
      <input
        type="tel"
        ref="code2"
        class="code"
        v-model="code[1]"
        @keydown="codeDown($event, 2)"
        @input="codeInput()"
        maxlength="1"
      />
      <input
        type="tel"
        ref="code3"
        class="code"
        v-model="code[2]"
        @keydown="codeDown($event, 3)"
        @input="codeInput()"
        maxlength="1"
      />
      <input
        type="tel"
        ref="code4"
        class="code"
        v-model="code[3]"
        @keydown="codeDown($event, 4)"
        @input="codeInput()"
        maxlength="1"
      />
      <input
        type="tel"
        ref="code5"
        class="code"
        v-model="code[4]"
        @keydown="codeDown($event, 5)"
        @input="codeInput()"
        maxlength="1"
      />
      <input
        type="tel"
        ref="code6"
        class="code"
        v-model="code[5]"
        @keydown="codeDown($event, 6)"
        @input="codeInput()"
        maxlength="1"
      />
    </template>

    <template v-else-if="type === 'disable'">
      <input
        type="text"
        class="input"
        @focus="fucused"
        @blur="blured"
        :id="id"
        :value="value"
        v-on:input="$emit('input', $event.target.value)"
        disabled
      />

      <div class="message" v-if="message.length">{{ message }}</div>
    </template>

    <template v-else-if="type === 'date'">
      <div class="input-box date-input">
        <input
          class="input"
          @focus="fucused"
          @blur="maskInput"
          :placeholder="$t('public')['year']"
          v-model="yearCopy"
          type="number"
        />
        <div>/</div>
        <input
          class="input"
          @focus="fucused"
          @blur="maskInput"
          :placeholder="$t('public')['month']"
          v-model="monthCopy"
          type="number"
          min="1"
          max="12"
        />
        <div>/</div>
        <input
          class="input"
          @focus="fucused"
          @blur="maskInput"
          :placeholder="$t('public')['day']"
          v-model="dayCopy"
          type="number"
          min="1"
          max="31"
        />
      </div>

      <div class="message" v-if="message.length">{{ message }}</div>
    </template>

    <template v-else-if="type === 'color'" class="color-picker">
      <input
        type="color"
        class="input color-input"
        @keyup.enter="enterInput($event)"
        @focus="fucused"
        @blur="blured"
        :placeholder="label"
        :id="id"
        :value="value"
        v-on:input="$emit('input', $event.target.value)"
      />

      <div class="color-code">{{ value }}</div>
      <div class="error" v-if="error.length">{{ error }}</div>
    </template>

    <template v-else>
      <input
        type="text"
        class="input"
        @keyup.enter="enterInput($event)"
        @focus="fucused"
        @blur="blured"
        :placeholder="label"
        :id="id"
        :value="value"
        v-on:input="$emit('input', $event.target.value)"
      />

      <div class="error" v-if="error.length">{{ error }}</div>
    </template>
  </div>
</template>

<script>
import ClickOutside from "vue-click-outside";

export default {
  props: {
    id: {
      type: String,
    },
    type: {
      type: String,
    },
    label: {
      type: String,
    },
    value: {},

    year: {},
    month: {},
    day: {},

    error: {
      type: String,
      default: "",
    },
    message: {
      type: String,
      default: "",
    },

    dropdown: {},
    enDropdown: {},

    items: {},
    fnLabel: {},
    enLabel: {},
    selector: {},
    selectorValue: {},
  },

  data() {
    return {
      isFocused: false,
      bordered: false,
      inputValue: "",
      code: ["", "", "", "", "", ""],
      dropdownMenu: "",
      menu: "close",
      dropdownItems: [],

      showDropMenu: false,
      tag: "",
      tags: [],

      yearCopy: "",
      monthCopy: "",
      dayCopy: "",
    };
  },

  methods: {
    fucused: function () {
      this.isFocused = true;
      this.bordered = true;
      this.showDropMenu = true;
    },

    blured: function () {
      this.bordered = false;

      if (!this.$props.value) {
        this.isFocused = false;
      }
    },

    toggleType: function () {
      if (this.$refs.input.type === "text") this.$refs.input.type = "password";
      else this.$refs.input.type = "text";
    },

    codeDown: function (event, code) {
      if (event.key === "Backspace") {
        if (code !== 1) {
          setTimeout(() => {
            this.$refs["code" + (code - 1)].focus();
            this.$refs["code" + (code - 1)].select();
          }, 10);
        }
      } else {
        if (code !== 6 && event.key) {
          setTimeout(() => {
            this.$refs["code" + (code + 1)].focus();
            this.$refs["code" + (code + 1)].select();
          }, 10);
        } else {
          setTimeout(() => {
            this.$refs["code5"].blur();
          }, 10);
        }
      }
    },

    addTag(event) {
      if (event == "Enter" || (event.key == "Enter" && this.tag)) {
        this.tags.push(this.tag);
        this.tag = "";
        this.$emit("input", this.tags);
      }
    },

    removeTag(index) {
      this.tags.splice(index, 1);
      this.$emit("input", this.tags);
    },

    codeInput: function () {
      this.$emit(
        "input",
        "" +
          this.code[0] +
          this.code[1] +
          this.code[2] +
          this.code[3] +
          this.code[4] +
          this.code[5]
      );
    },

    phoneNumberInput: function (event) {
      let phoneInput = event.target;
      let phoneInputValue = phoneInput.value;
      let phoneInputValueLength = phoneInputValue.length;
      let phoneInputValueLastTwo = phoneInputValue.slice(
        Math.max(phoneInputValue.length - 3, 0)
      );
      // allow only numbers
      if (!(event.key > -1 && event.key < 10) && !(event.key === "Backspace")) {
        event.preventDefault();
      }
      if (event.key === "Backspace") {
        // if end of string is white space,replaces white spaces and the last character,
        if (phoneInputValueLength == 6 || phoneInputValueLength == 10) {
          event.target.value = phoneInputValue.substring(
            0,
            phoneInputValue.length - 1
          );
        }
        event.stopPropagation();
      } else if (phoneInputValueLength == 4 || phoneInputValueLength == 8) {
        event.target.value = phoneInputValue + "-";
      }
    },

    priceNumberInput: function (event) {
      let phoneInput = event.target;
      let phoneInputValue = phoneInput.value;
      let phoneInputValueLength = phoneInputValue.length;
      let phoneInputValueLastTwo = phoneInputValue.substring(
        phoneInputValue.length - 1
      );
      // allow only numbers
      if (!(event.key > -1 && event.key < 10) && !(event.key === "Backspace")) {
        event.preventDefault();
      }
      if (event.key === "Backspace") {
        if (
          phoneInputValueLength == 5 ||
          phoneInputValueLength == 9 ||
          phoneInputValueLength == 11
        ) {
          // event.target.value = phoneInputValue.substring(0, phoneInputValue.length - 1);
        }
        event.stopPropagation();
      } else if (
        phoneInputValueLength == 3 ||
        phoneInputValueLength == 7 ||
        phoneInputValueLength == 11
      ) {
        //event.target.value = phoneInputValue + ",";
      }
    },

    birthdateInput: function (event) {
      let birthdate = event.target.value;

      // allow only numbers
      if (!(event.key > -1 && event.key < 10) && !(event.key === "Backspace")) {
        event.preventDefault();
      }

      if (event.key === "Backspace") {
        if (birthdate.length == 6 || birthdate.length == 9) {
          // remove last char('/')
          event.target.value = birthdate.substring(0, birthdate.length - 1);
        }
      } else if (birthdate.length == 4 || birthdate.length == 7) {
        event.target.value = birthdate + "/";
      }
    },

    filterDropdown: function (event) {
      let inputValue = event.target.value;
      let filteredList = [];
      let i;
      for (i = 0; i < this.dropdown.length; i++) {
        if (this.dropdown[i].includes(inputValue)) {
          filteredList.push(this.dropdown[i]);
        }
      }

      this.dropdownMenu = filteredList;
    },

    filterDropdown2: function (event) {
      let inputValue = event.target.value.toLowerCase();
      let filteredList = [];

      if (this.$i18n.locale === "fa") {
        for (let item of this.items) {
          if (item[this.fnLabel].toLowerCase().includes(inputValue)) {
            filteredList.push(item);
          }
        }
      } else {
        for (let item of this.items) {
          if (item[this.enLabel].toLowerCase().includes(inputValue)) {
            filteredList.push(item);
          }
        }
      }
      this.dropdownItems = filteredList;

      if (inputValue === "") {
        // remove item
        this.$emit("selectorValue", "");
      }
    },

    enterInput: function (event) {
      //if (event.target.offsetParent.nextElementSibling.getElementsByTagName("input")[0]) {
      //event.target.offsetParent.nextElementSibling.getElementsByTagName("input")[0].focus();
      //}
    },

    outSideClick: function () {
      this.showDropMenu = false;
    },

    maskInput: function () {
      if (!this.dayCopy) this.dayCopy = "01";
      else if (this.dayCopy.length === 1) this.dayCopy = "0" + this.dayCopy;
      else if (parseInt(this.dayCopy) > 31) this.dayCopy = 31;
      else if (parseInt(this.dayCopy) < 0) this.dayCopy = 1;

      if (!this.monthCopy) this.monthCopy = "01";
      else if (this.monthCopy.length === 1)
        this.monthCopy = "0" + this.monthCopy;
      else if (parseInt(this.monthCopy) > 12) this.monthCopy = 12;
      else if (parseInt(this.monthCopy) < 0) this.monthCopy = 1;

      let sign = "";
      if (this.yearCopy[0] === "-") {
        sign = "-";
        this.yearCopy = this.yearCopy.slice(1);
      }

      if (!this.yearCopy) this.yearCopy = "0000";
      else if (this.yearCopy.length < 4) {
        for (let i = this.yearCopy.length; i < 4; i++) {
          this.yearCopy = "0" + this.yearCopy;
        }
      }

      this.yearCopy = sign + this.yearCopy;

      this.$emit("input", [this.yearCopy, this.monthCopy, this.dayCopy]);
    },
  },
  created() {
    if (this.$props.value) {
      this.isFocused = true;
    }

    if (this.dropdown) {
      this.dropdownMenu = this.dropdown;
    }

    if (this.items) {
      this.dropdownItems = this.items;
    }
  },

  mounted() {
    if (this.year && this.month && this.day) {
      this.yearCopy = JSON.parse(JSON.stringify(this.year));
      this.monthCopy = JSON.parse(JSON.stringify(this.month));
      this.dayCopy = JSON.parse(JSON.stringify(this.day));
    }
  },

  watch: {
    value: function () {
      if (this.$props.value) this.isFocused = true;
    },

    "$i18n.locale": function () {
      if (this.$i18n.locale === "fa") {
        this.dropdownMenu = this.dropdown;

        if (this.items) {
          this.items.push({});
          this.items.pop();
        }
      } else {
        this.dropdownMenu = this.enDropdown;

        if (this.items) {
          this.items.push({});
          this.items.pop();
        }
      }
    },

    items: function () {
      this.dropdownItems = this.items;
    },
    year: function () {
      if (this.year === "" && this.month === "" && this.day === "") {
        this.yearCopy = "";
        this.monthCopy = "";
        this.dayCopy = "";
      }
    },
  },

  directives: {
    ClickOutside,
  },
};
</script>

<style lang="scss" scoped>
/* Style Of Inputs */
.form-group {
  position: relative;
  background-color: transparent;
  border-radius: 5px;
  border: 1px solid transparent;
  border-radius: 2px;
  transition: 0.7s;
  margin-bottom: 10px;
  min-height: 70px;

  &.bordered {
  }

  &.en {
    input {
      direction: ltr;
      text-align: left;
    }
  }

  .label {
    position: absolute;
    top: 50%;
    transform: translateY(-50%);
    left: 0px;
    background-color: transparent;
    z-index: 10;
    transition: 0.3s all;
    padding: 0 5px;
    font-size: 12px;
    border-radius: 5px;
    cursor: text;
    color: #aaaaaa;
    font-weight: 400 !important;

    &.credit-input-label {
      font-size: 14px;
    }
  }

  .input {
    position: relative;
    width: 100%;
    padding: 15px 8px;
    background-color: var(--color-input-bg);
    border: none;
    color: var(--color-text-primary);
    outline: none;
    font-size: 14px;
    font-weight: 400;
    border-radius: 4px;
    outline: none;
    box-shadow: var(--box-shadow-input);
    border: 1px solid transparent;
    transition: 0.7s all;

    &::placeholder {
      color: var(--color-text-primary);
      font-weight: 400;
    }

    &.credit-input {
      font-size: 14px;
    }

    &.color-input {
      padding: 0;
      height: 50px;
    }
  }

  textarea {
    width: 100% !important;
    height: 200px;
    resize: none;
    background-color: var(--color-input-bg);
    color: var(--color-text-primary);
    outline: none;
    border: none;
    border-radius: 4px;
    padding: 15px 8px;
    border: 1px solid transparent;
    box-shadow: var(--box-shadow-input);
    transition: 0.7s all;

    &::placeholder {
      color: #d6d6d6;
      font-weight: 400;
    }
  }

  .error {
    margin-top: 5px;
    left: 5px;
    font-size: 12px;
    color: #eb5757;
    font-weight: 300;
    opacity: 1;
  }

  .message {
    position: absolute;
    bottom: -17px;
    left: 5px;
    font-size: 16px;
    color: #000;
    font-weight: 300;
    opacity: 1;
  }

  .dropdown {
    width: 100%;
    background-color: var(--color-input-bg);
    padding: 10px 5px;
    position: absolute;
    max-height: 0px;
    overflow: hidden;
    top: 45px;
    opacity: 0;
    border-radius: 0px 0px 4px 4px;
    box-shadow: 0px 5px 4px -2px rgba(0, 0, 0, 0.15);

    &.active {
      opacity: 1;
      max-height: 800px;
      z-index: 800 !important;
    }

    .option {
      font-size: 14px;
      color: var(--color-text-secondary);
      padding: 10px 10px;
      cursor: pointer;

      &:hover {
        background-color: rgba(189, 189, 189, 0.28);
      }
    }
  }

  .arrow {
    position: absolute;
    top: 15px;
    z-index: 0;
  }
}

.form-group-code {
  display: flex;
  justify-content: center;
  padding: 0px;
  border: none !important;

  .code {
    width: 30px;
    text-align: center;
    padding: 0;
    height: 30px;
    background-color: transparent;
    border: none;
    border-bottom: 1px solid #27ae60;
    font-size: 20px;
    font-weight: 400;
    margin: 0px 10px;
    outline: none !important;
    transition: 0.5s all;
    color: var(--color-text-primary);
  }
}

.focused {
  .label {
    transform: translate(5px, -32px);
    background: white;
    font-size: 13px;
    font-weight: 500;
    color: #000;
  }
}

.form-error {
  input,
  textarea {
    border: 1px solid #eb5757 !important;
  }

  .code {
    border-color: #ff6961;
  }

  .label {
    color: red;
  }
}

.form-message {
  margin-bottom: 20px;

  input {
    color: #000 !important;
  }

  .label {
  }
}

.hide-password {
  position: absolute;
  top: 25px;
  transform: translateY(-50%);
  left: 15px;
  width: 20px;
  height: 25px;
  z-index: 10;
  cursor: pointer;

  .hide-icon {
    fill: #9a9797;
    fill-rule: evenodd;
  }

  &:hover {
    opacity: 0.6;
  }
}

.search-img {
  position: absolute;
  top: 50%;
  left: 10px;
  transform: translateY(-100%);
}

.en .search-img {
  right: 10px;
  left: auto;
}

.dropdown2 {
  width: 100%;
  background-color: var(--color-input-bg);
  padding: 10px 5px;
  position: absolute;
  max-height: 0px;
  overflow: hidden;
  top: 45px;
  opacity: 0;
  border-radius: 0px 0px 4px 4px;
  box-shadow: 0px 5px 4px -2px rgba(0, 0, 0, 0.15);

  &.active {
    opacity: 1;
    max-height: 300px;
    overflow: auto;
    z-index: 800 !important;
  }

  .option {
    font-size: 14px;
    color: var(--color-text-secondary);
    padding: 10px 10px;
    cursor: pointer;

    &:hover {
      background-color: rgba(189, 189, 189, 0.28);
    }
  }
}

.arrow.active {
  transform: rotate(180deg);
}

.date-input {
  flex-grow: 1;
  background-color: var(--color-input-bg);
  border-radius: 5px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 25px;
  font-weight: 300;
  color: var(--color-text-primary);
  direction: ltr;

  width: 70%;

  input {
    width: 40px;
    border: none;
    margin: 0px 5px;
    background-color: transparent;
    text-align: center;
    color: var(--color-text-primary);
  }
}

.en {
  .date-input {
    direction: ltr !important;
  }
}

.fa {
  .data-input {
    border: 1px solid red;
    direction: ltr;
  }
}

.color-code {
  display: flex;
  justify-content: flex-end;
  color: var(--color-text-primary);
}
</style>
