<script>
  export let count = 5;
</script>

<p class="sr-only" role="status">Loading notifications...</p>
<ul class="sheet rows" aria-hidden="true">
  {#each Array(count) as _, index (index)}
    <li>
      <div class="skeleton-box picture"></div>
      <div class="lines">
        <div class="skeleton-box"></div>
        <div class="skeleton-box short"></div>
      </div>
    </li>
  {/each}
</ul>

<style>
  .rows {
    padding: var(--s1) 20px;
  }

  .picture {
    width: 44px;
    height: 44px;
    border-radius: var(--r2);
  }

  .lines {
    display: grid;
    flex: 1;
    gap: var(--s2);
  }

  .lines .skeleton-box {
    width: 62%;
    height: 12px;
  }

  .lines .short {
    width: 20%;
  }
</style>
