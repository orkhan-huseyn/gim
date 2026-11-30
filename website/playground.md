---
layout: page
title: Playground
---

<script setup>
import Playground from './.vitepress/theme/playground/Playground.vue'
</script>

<div class="playground-page">

# Playground

Write Pun and run it in your browser. The Pun compiler and Go's own compiler
and linker run as WebAssembly, so nothing is sent to a server. The first run
downloads the compilers, about 20 MB; later runs are quick.

<Playground />

</div>

<style>
.playground-page {
  max-width: 960px;
  margin: 0 auto;
  padding: 32px 24px 64px;
}
.playground-page h1 {
  font-family: 'Fredoka', sans-serif;
  font-size: 36px;
  margin-bottom: 8px;
}
</style>
