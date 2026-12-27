<script lang="ts" module>
  // One set, drawn for this client: a 24 unit grid, a 2 unit stroke, square ends and mitred corners like the monogram.
  const paths = {
    home: "M4 11 12 4l8 7v9h-5v-6H9v6H4Z",
    search: "M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14ZM16 16l5 5",
    bell: "M6 17v-7a6 6 0 0 1 12 0v7M3 17h18M10 21h4",
    message: "M3 4h18v13H11l-5 4v-4H3Z",
    bookmark: "M6 3h12v18l-6-5-6 5Z",
    community: "M8.5 4a3.5 3.5 0 1 0 0 7 3.5 3.5 0 0 0 0-7ZM2 20v-5h13v5M16 4.5a3.5 3.5 0 0 1 0 6M18.5 15H22v5",
    person: "M12 3a4 4 0 1 0 0 8 4 4 0 0 0 0-8ZM4 21v-6h16v6",
    shield: "M12 3l8 3v7l-8 8-8-8V6Z",
    settings: "M3 7h9M18 7h3M3 17h3M12 17h9M15 4v6M9 14v6",
    plus: "M12 5v14M5 12h14",
    close: "M5 5l14 14M19 5 5 19",
    menu: "M3 6h18M3 12h18M3 18h18",
    dots: "M4 12h2M11 12h2M18 12h2",
    repost: "M3 11V6h15M15 2.5 18.5 6 15 9.5M21 13v5H6M9 14.5 5.5 18 9 21.5",
    heart: "M12 20 3.5 11.5V7L7 3.5h1.5L12 7l3.5-3.5H17L20.5 7v4.5Z",
    eye: "M2 12l5-5.5h10L22 12l-5 5.5H7ZM12 10v4",
    image: "M3 4h18v16H3ZM3 16l5-5 5 5 3-3 5 5M16 8.5h1",
    send: "M4 4l17 8-17 8 3-8ZM7 12h7",
    back: "M20 12H5M11 5l-7 7 7 7",
    info: "M4 4h16v16H4ZM12 11v5M12 7.5v1",
    invite: "M9 4a3.5 3.5 0 1 0 0 7 3.5 3.5 0 0 0 0-7ZM2 20v-5h14v5M19 6v8M15 10h8",
    sun: "M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8ZM12 2v2M12 20v2M2 12h2M20 12h2M5 5l1.5 1.5M17.5 17.5 19 19M19 5l-1.5 1.5M6.5 17.5 5 19",
    moon: "M20 14A8.5 8.5 0 1 1 10 4a7 7 0 0 0 10 10Z",
    check: "M4 12l6 6L20 6",
    down: "M5 9l7 7 7-7",
    left: "M15 5l-7 7 7 7",
    right: "M9 5l7 7-7 7",
    pin: "M8 3h8v6l3 4H5l3-4ZM12 13v8",
    flag: "M5 22V4h14l-4 4 4 4H5",
    block: "M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18ZM5.6 5.6l12.8 12.8",
    globe: "M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18ZM3 12h18M12 3l4 9-4 9-4-9Z",
    label: "M8 4h12l-6 16H2Z",
    undo: "M8 4 4 8l4 4M4 8h16v11H9",
    logout: "M14 4H4v16h10M10 12h11M17 8l4 4-4 4",
  };
  export type IconName = keyof typeof paths;
</script>

<script lang="ts">
  export let name: IconName;
  export let size = 22;
  export let filled = false;
</script>

<svg viewBox="0 0 24 24" width={size} height={size} fill={filled ? "currentColor" : "none"} stroke="currentColor" stroke-width="2" stroke-miterlimit="8" aria-hidden="true">
  <path d={paths[name]}></path>
</svg>
