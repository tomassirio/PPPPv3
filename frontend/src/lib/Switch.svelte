<script lang="ts">
	// An on/off setting: a native checkbox that says it is a switch.
	let { label, checked, onchange }: { label: string; checked: boolean; onchange: (on: boolean, box: HTMLInputElement) => void } = $props();
</script>

<label>
	<span>{label}</span>
	<input type="checkbox" role="switch" {checked} onchange={(e) => onchange(e.currentTarget.checked, e.currentTarget)} />
</label>

<style>
	label {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		min-height: 48px;
		cursor: pointer;
	}
	span {
		display: grid;
		gap: 2px;
		font-weight: 500;
	}
	input {
		appearance: none;
		flex: none;
		position: relative;
		width: 46px;
		height: 26px;
		margin: 0;
		border-radius: 999px;
		border: 1px solid var(--border-strong);
		background: var(--sunk);
		cursor: pointer;
		transition: background 160ms ease;
	}
	input::before {
		content: '';
		position: absolute;
		top: 3px;
		left: 3px;
		width: 18px;
		height: 18px;
		border-radius: 50%;
		background: var(--muted);
		transition: translate 160ms ease;
	}
	input:checked {
		background: var(--accent);
		border-color: transparent;
	}
	input:checked::before {
		translate: 20px 0;
		background: #fff;
	}
	@media (prefers-reduced-motion: reduce) {
		input,
		input::before {
			transition: none;
		}
	}
</style>
