<script lang="ts">
	// An on/off setting: a native checkbox that says it is a switch.
	let {
		label,
		checked,
		disabled = false,
		onchange
	}: { label: string; checked: boolean; disabled?: boolean; onchange: (on: boolean, box: HTMLInputElement) => void } = $props();
</script>

<label class:disabled>
	<span>{label}</span>
	<input type="checkbox" role="switch" {checked} {disabled} onchange={(e) => onchange(e.currentTarget.checked, e.currentTarget)} />
</label>

<style>
	label {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		min-height: 60px;
		box-sizing: border-box;
		padding: 0.4rem 1.5rem 0.5rem;
		background: var(--black);
		color: var(--cream);
		clip-path: polygon(1% 0, 99% 5px, 100% calc(100% - 5px), 0 100%);
		cursor: pointer;
	}
	label:hover:not(.disabled) {
		background: #2b1d28;
	}
	label.disabled {
		opacity: 0.48;
		cursor: not-allowed;
	}
	label.disabled input {
		cursor: not-allowed;
	}
	label:has(:focus-visible) {
		outline: 3px solid var(--accent-tint);
		outline-offset: -4px;
	}
	span {
		font: 400 1.2rem/1.2 var(--poster);
		letter-spacing: -0.02em;
	}
	input {
		appearance: none;
		flex: none;
		position: relative;
		width: 84px;
		height: 38px;
		margin: 0;
		border: 0;
		border-radius: 0;
		outline: 0;
		background: #4a3d45;
		clip-path: polygon(9px 0, 100% 0, calc(100% - 9px) 100%, 0 100%);
		cursor: pointer;
		transition: background 160ms ease;
	}
	input::before {
		content: '';
		position: absolute;
		top: 5px;
		left: 8px;
		width: 34px;
		height: 28px;
		background: #b9adb4;
		clip-path: polygon(6px 0, 100% 0, calc(100% - 6px) 100%, 0 100%);
		transition: translate 160ms ease;
	}
	input:checked {
		background: var(--accent);
	}
	input:checked::before {
		translate: 34px 0;
		background: var(--cream);
	}
	@media (prefers-reduced-motion: reduce) {
		input,
		input::before {
			transition: none;
		}
	}
</style>
