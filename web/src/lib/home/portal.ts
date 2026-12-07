// Moves an element to the end of <body>, so a fixed tooltip is never clipped
// or stacked under a panel. Use it on the only element of an {#if} block:
// Svelte removes that element itself when the block ends.

export function portal(node: HTMLElement): { destroy(): void } {
	document.body.appendChild(node);
	return {
		destroy() {
			node.remove();
		}
	};
}
