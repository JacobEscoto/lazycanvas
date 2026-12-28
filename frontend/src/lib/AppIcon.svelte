<script lang="ts">
  import appIcon from "../assets/icons/app.svg?url";

  let { size = 24 }: { size?: number } = $props();
</script>

<img
  src={appIcon}
  width={size}
  height={size}
  alt=""
  aria-hidden="true"
  draggable="false"
/>

