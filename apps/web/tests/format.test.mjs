import test from "node:test";
import assert from "node:assert/strict";
import {
  digits,
  timeFa,
  dayTehran,
  dayOffset,
  toman,
  dateFa,
} from "../lib/format.ts";
test("normalizes Persian and Arabic-Indic digits without losing leading zeros", () =>
  assert.equal(digits("۰۹۰٠٠٠۰۰۰۰۲"), "09000000002"));
test("displays integer rial in toman, rejects rounding", () => {
  assert.equal(toman(9900000), "۹۹۰٬۰۰۰ تومان");
  assert.throws(() => toman(9900001));
  assert.throws(() => toman(Number.MAX_SAFE_INTEGER + 1));
});
test("Tehran midnight, Jalali date, and Gregorian query date", () => {
  assert.equal(dayTehran(new Date("2027-01-02T20:30:00Z")), "2027-01-03");
  assert.equal(timeFa("2027-01-03T12:30:00Z"), "۱۶:۰۰");
  assert.match(dateFa("2027-01-03T12:30:00Z"), /۱۳ دی/);
  assert.equal(dayOffset("2026-12-31", 1), "2027-01-01");
});
