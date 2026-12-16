export type ButtonVariant = 'primary' | 'secondary' | 'outline' | 'danger' | 'success';
export type ButtonSize = 'sm' | 'md' | 'lg';

export interface ButtonStyle {
  // primary: the main action of a form or page. outline: a secondary choice that still stands out.
  // secondary: a quiet action (cancel, edit). danger: something destructive. success: approve.
  variant?: ButtonVariant;
  // sm is for rows and toolbars, md for buttons beside form fields, lg for the main button of a page
  size?: ButtonSize;
  // fills the width of its container
  full?: boolean;
  // a secondary button that is switched on, such as the chosen one of a few ranges
  selected?: boolean;
}

const base =
  'font-label inline-flex cursor-pointer items-center justify-center rounded-control text-sm font-semibold disabled:cursor-not-allowed disabled:opacity-50';

const sizes: Record<ButtonSize, string> = {
  sm: 'h-9 px-3',
  md: 'h-11 px-4',
  lg: 'h-12 px-4',
};

const variants: Record<ButtonVariant, string> = {
  primary: 'chamfer bg-accent text-accent-ink hover:text-accent-ink enabled:hover:bg-accent-hover',
  secondary: 'border border-border text-text-muted hover:text-text',
  outline: 'border border-accent text-accent hover:text-accent-hover',
  danger: 'border border-danger/40 text-danger hover:bg-danger-muted',
  success: 'bg-success text-bg hover:opacity-90',
};

// The classes of a button, for something that is not a <button> but should look like one, such as
// a Link. Use Button for a real button.
export function buttonClass({ variant = 'secondary', size = 'md', full = false, selected = false }: ButtonStyle = {}) {
  const look = variant === 'secondary' && selected ? 'border border-accent text-text' : variants[variant];
  return `${base} ${sizes[size]} ${look}${full ? ' w-full' : ''}`;
}
