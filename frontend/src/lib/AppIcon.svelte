<script lang="ts">
  import appIcon from "../assets/icons/app.svg?url";
  import appIconMonochromatic from "../assets/icons/app-alt.svg?url";

  let { size = 24, monochromatic = false }: { size?: number; monochromatic?: boolean } = $props();
</script>

<img
  src={monochromatic ? appIconMonochromatic : appIcon}
  width={size}
  height={size}
  alt=""
  aria-hidden="true"
  draggable="false"
/>

