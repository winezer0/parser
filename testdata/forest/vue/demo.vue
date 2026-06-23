<template>
  <div class="app">
    <h1>{{ title }}</h1>
  </div>
</template>

<script>
export default {
  name: 'App',
  data() {
    return {
      title: 'Hello Vue'
    }
  },
  methods: {
    handleClick() {
      console.log('clicked')
    }
  }
}
</script>

<style scoped>
.app { color: blue; }
</style>
