<script lang="ts">
	import { DropdownMenu as DropdownMenuPrimitive } from "bits-ui";
	import { AltArrowRightLinear } from "@icons-d2/svelte";
	import { cn } from "$lib/utils.js";

	let {
		ref = $bindable(null),
		class: className,
		inset,
		children,
		...restProps
	}: DropdownMenuPrimitive.SubTriggerProps & {
		inset?: boolean;
	} = $props();
</script>

<DropdownMenuPrimitive.SubTrigger
	bind:ref
	data-slot="dropdown-menu-sub-trigger"
	data-inset={inset}
	class={cn(
		"flex cursor-default select-none items-center gap-2 rounded-sm px-2 py-1.5 text-sm text-[#e8ecf3] outline-hidden data-inset:pl-8 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4 focus:bg-[#2a2a2e] focus:text-[#f4f4f5] data-open:bg-[#2a2a2e] data-open:text-[#f4f4f5]",
		className
	)}
	{...restProps}
>
	{@render children?.()}
	<AltArrowRightLinear size={14} class="ml-auto" aria-hidden="true" />
</DropdownMenuPrimitive.SubTrigger>
