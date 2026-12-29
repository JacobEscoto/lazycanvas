<script lang="ts">
	import { Checkbox as CheckboxPrimitive } from "bits-ui";
	import MinusIcon from '@lucide/svelte/icons/minus';
	import CheckIcon from '@lucide/svelte/icons/check';
	import { cn, type WithoutChildrenOrChild } from "$lib/utils.js";

	let {
		ref = $bindable(null),
		checked = $bindable(false),
		indeterminate = $bindable(false),
		class: className,
		...restProps
	}: WithoutChildrenOrChild<CheckboxPrimitive.RootProps> = $props();
</script>

<CheckboxPrimitive.Root
	bind:ref
	data-slot="checkbox"
	class={cn(
		"border-muted-foreground/50 bg-input data-checked:bg-primary-foreground data-checked:text-background data-checked:border-primary-foreground data-[state=indeterminate]:bg-primary-foreground data-[state=indeterminate]:text-background data-[state=indeterminate]:border-primary-foreground aria-invalid:aria-checked:border-primary-foreground aria-invalid:border-destructive focus-visible:border-primary-foreground focus-visible:ring-primary-foreground/40 aria-invalid:ring-destructive/20 flex size-4 items-center justify-center rounded-[4px] border shadow-xs transition-shadow group-has-disabled/field:opacity-50 focus-visible:ring-3 aria-invalid:ring-3 group-has-[:focus-visible]/field-label:ring-0 group-has-[:focus-visible]/field-label:not-data-checked:border-border group-has-[:focus-visible]/field-label:data-checked:border-primary-foreground peer relative shrink-0 outline-none after:absolute after:-inset-x-3 after:-inset-y-2 disabled:cursor-not-allowed disabled:opacity-50",
		className
	)}
	bind:checked
	bind:indeterminate
	{...restProps}
>
	{#snippet children({ checked, indeterminate })}
		<div
			data-slot="checkbox-indicator"
			class="[&>svg]:size-3.5 grid place-content-center text-current transition-none"
		>
			{#if indeterminate}
				<MinusIcon  />
			{:else if checked}
				<CheckIcon  />
			{/if}
		</div>
	{/snippet}
</CheckboxPrimitive.Root>
