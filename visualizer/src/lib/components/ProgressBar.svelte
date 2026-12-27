<!-- Indeterminate progress bar. -->
<div
	class="h-2 w-full overflow-hidden rounded-base bg-surface-200 dark:bg-surface-700"
	role="progressbar"
	aria-label="Loading"
>
	<div class="meter h-full w-full rounded-base bg-surface-900 dark:bg-surface-50"></div>
</div>

<style>
	.meter {
		transform-origin: 0% 50%;
		animation: indeterminate 2s infinite linear;
	}

	@keyframes indeterminate {
		0% {
			transform: translateX(0) scaleX(0);
		}
		40% {
			transform: translateX(0) scaleX(0.4);
		}
		100% {
			transform: translateX(100%) scaleX(0.5);
		}
	}
</style>
