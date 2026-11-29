<script lang="ts">
  import Icon from './Icon.svelte'
  import type { IconName } from './types'

  interface Props {
    name: IconName;
    label: string;
    title?: string;
    disabled?: boolean;
    primary?: boolean;
    onclick?: (ev: MouseEvent) => void;
  }

  let {
    name,
    label,
    title = '',
    disabled = false,
    primary = false,
    onclick
  }: Props = $props();
</script>

<button
  class="btn btn-icon"
  class:btn-primary={primary}
  {disabled}
  aria-label={label}
  title={title || label}
  type="button"
  {onclick}
>
  <Icon {name} />
</button>

<style>
  .btn-icon {
    min-width: 32px;
    width: 32px;
    padding: 0;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }
</style>
