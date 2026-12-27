import type en from './locales/en';
import { arabicPluralRule, russianPluralRule } from './plural-rules';

export type MessageSchema = typeof en;

export default defineI18nConfig(() => ({
  fallbackLocale: 'en',
  legacy: false,
  locale: 'en',
  pluralRules: {
    ar: arabicPluralRule,
    ru: russianPluralRule,
  },
}));
