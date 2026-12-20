/**
 * Password generation and clipboard helpers shared by the admin screens.
 */

const UPPERCASE = 'ABCDEFGHJKLMNPQRSTUVWXYZ';
const LOWERCASE = 'abcdefghijkmnopqrstuvwxyz';
const DIGITS = '23456789';
const SYMBOLS = '!#%+-_=?@';
const ALL_CHARS = UPPERCASE + LOWERCASE + DIGITS + SYMBOLS;

/** Cryptographically strong random integer in [0, max). */
function randomInt(max: number): number {
  const buffer = new Uint32Array(1);
  crypto.getRandomValues(buffer);
  return buffer[0]! % max;
}

function pick(alphabet: string): string {
  return alphabet[randomInt(alphabet.length)]!;
}

/** Builds a password that always contains every character class (letters, digits, symbols). */
export function generatePassword(length = 16): string {
  const chars = [pick(UPPERCASE), pick(LOWERCASE), pick(DIGITS), pick(SYMBOLS)];
  while (chars.length < length) chars.push(pick(ALL_CHARS));
  for (let i = chars.length - 1; i > 0; i -= 1) {
    const j = randomInt(i + 1);
    [chars[i], chars[j]] = [chars[j]!, chars[i]!];
  }
  return chars.join('');
}

/**
 * Copies text to the clipboard.
 * navigator.clipboard is unavailable on plain-HTTP origins, hence the fallback.
 */
export async function copyText(text: string): Promise<boolean> {
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text);
      return true;
    }
    const textarea = document.createElement('textarea');
    textarea.value = text;
    textarea.setAttribute('readonly', '');
    textarea.style.position = 'fixed';
    textarea.style.opacity = '0';
    document.body.appendChild(textarea);
    textarea.select();
    const copied = document.execCommand('copy');
    document.body.removeChild(textarea);
    return copied;
  } catch {
    return false;
  }
}
