<script lang="ts">
  import { link } from "svelte-routing";
  import Logo from "../Logo.svelte";

  export let title: string;
  export let text = "";
</script>

<div class="auth">
  <header class="panel"><a href="/landing" use:link aria-label="AY.com, start page"><Logo height={300} /></a></header>
  <main>
    <div class="column">
      <h1>{title}</h1>
      {#if text}<p class="intro">{text}</p>{/if}
      <slot />
    </div>
  </main>
</div>

<style>
  .auth {
    display: grid;
    grid-template-columns: 50vw minmax(0, 1fr);
    min-height: 100dvh;
    background: var(--auth-ground);
  }

  /* The panel is cut at the angle of the monogram's long stroke: tan(27.6deg) of the window height */
  .panel {
    position: sticky;
    top: 0;
    display: grid;
    place-items: center;
    height: 100dvh;
    padding-right: 22dvh;
    background: var(--auth-panel);
    color: var(--auth-mark);
    clip-path: polygon(0 0, 100% 0, calc(100% - 52.3dvh) 100%, 0 100%);
  }

  .panel a {
    color: inherit;
  }

  .panel a:focus-visible {
    outline: 3px solid var(--auth-mark);
    outline-offset: 10px;
  }

  main {
    display: grid;
    align-content: center;
    justify-items: center;
    padding: var(--s7) var(--s5);
  }

  .column {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 18px;
    width: 100%;
    max-width: 420px;
  }

  h1 {
    font-size: 2.25rem;
    letter-spacing: -0.015em;
  }

  .intro {
    margin-top: -8px;
    color: var(--text-secondary);
  }

  .column > :global(form) {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 18px;
  }

  .column :global(.alert) {
    margin: 0;
  }

  @media (max-width: 1000px) {
    .auth {
      grid-template-columns: minmax(0, 1fr);
      grid-template-rows: auto 1fr;
    }

    .panel {
      position: static;
      place-items: center start;
      height: 132px;
      margin-right: 18%;
      padding: 0 var(--s5);
      clip-path: polygon(0 0, 100% 0, calc(100% - 69px) 100%, 0 100%);
    }

    .panel :global(.logo) {
      width: auto;
      height: 84px;
    }

    main {
      align-content: start;
      padding: var(--s6) var(--s4);
    }

    h1 {
      font-size: var(--t-xl);
    }
  }

  @media (max-width: 700px) {
    .panel {
      height: 88px;
      padding: 0 var(--s4);
      clip-path: polygon(0 0, 100% 0, calc(100% - 46px) 100%, 0 100%);
    }

    .panel :global(.logo) {
      width: auto;
      height: 56px;
    }

    main {
      padding-top: var(--s5);
    }
  }
</style>
