// Russian messages use three forms: one (1, 21), few (2–4, 22–24), and many (0, 5–20).
export const russianPluralRule = (choice: number) => {
  const count = Math.abs(choice);
  const lastDigit = count % 10;
  const lastTwoDigits = count % 100;

  if (lastDigit === 1 && lastTwoDigits !== 11) return 0;
  if (lastDigit >= 2 && lastDigit <= 4 && (lastTwoDigits < 12 || lastTwoDigits > 14)) return 1;
  return 2;
};

// Arabic messages use six forms, in CLDR order: zero (0), one (1), two (2), few (3–10, 103–110), many (11–99, 111–199), other (100–102, 200…).
// Messages with another number of forms keep vue-i18n's default selection.
export const arabicPluralRule = (choice: number, choicesLength: number) => {
  if (choicesLength !== 6) {
    const count = Math.abs(choice);
    if (choicesLength === 2) return count ? (count > 1 ? 1 : 0) : 1;
    return count ? Math.min(count, 2) : 0;
  }
  const count = Math.abs(choice);
  const lastTwoDigits = count % 100;
  if (count === 0) return 0;
  if (count === 1) return 1;
  if (count === 2) return 2;
  if (lastTwoDigits >= 3 && lastTwoDigits <= 10) return 3;
  if (lastTwoDigits >= 11) return 4;
  return 5;
};
