import type { ButtonHTMLAttributes } from 'react';
import { buttonClass, type ButtonStyle } from './buttonClass';

type ButtonProps = ButtonStyle & ButtonHTMLAttributes<HTMLButtonElement>;

// Every text button of the site. className is for where the button sits (flex-1, mb-4), not for how
// it looks: change the variant or the size for that. Something that is not a <button> but should
// look like one, such as a Link, takes the classes from buttonClass.
export default function Button({ variant, size, full, selected, type = 'button', className = '', ...rest }: ButtonProps) {
  return <button type={type} className={`${buttonClass({ variant, size, full, selected })} ${className}`.trim()} {...rest} />;
}
