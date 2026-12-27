<script lang="ts">
  import mark from "../assets/dark_theme_logo.jpg";
  export let height = 34;
  const id = `ay-mark-${Math.random().toString(36).slice(2)}`;
</script>

<!-- The white monogram on black is a brightness mask, so one file gives a clean mark in any colour and on any ground. -->
<svg class="logo" role="img" aria-label="AY.com" viewBox="0 0 609 551" {height} width={(height * 609) / 551}>
  <mask {id}><image href={mark} x="-169.2" y="-229.9" width="942" height="1008" /></mask>
  <rect width="609" height="551" fill="currentColor" mask="url(#{id})" />
</svg>

<style>
  .logo {
    display: block;
    flex: none;
  }
</style>
