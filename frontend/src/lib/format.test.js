import { describe, it, expect } from 'vitest';
import {
  formatThousandInput,
  parseFormattedNumber,
  parseQuickEntryText,
  findGhostCompletion,
} from './format.js';

describe('format & ghost input helpers', () => {
  it('formats 1000 to 1.000 and large numbers with Indonesian dots', () => {
    expect(formatThousandInput('1000')).toBe('1.000');
    expect(formatThousandInput('1500000')).toBe('1.500.000');
    expect(formatThousandInput('001000')).toBe('1.000');
    expect(formatThousandInput('950')).toBe('950');
    expect(formatThousandInput('')).toBe('');
    expect(parseFormattedNumber('1.500.000')).toBe(1500000);
  });

  it('parses natural quick-entry strings with optional shorthand and income prefix', () => {
    expect(parseQuickEntryText('kopi kenangan 25000')).toEqual({
      type: 'expense',
      amount: 25000,
      note: 'kopi kenangan',
      formattedAmount: '25.000',
    });

    expect(parseQuickEntryText('Warung Soto 35rb')).toEqual({
      type: 'expense',
      amount: 35000,
      note: 'Warung Soto',
      formattedAmount: '35.000',
    });

    expect(parseQuickEntryText('+Gaji Bulanan 12.500.000')).toEqual({
      type: 'income',
      amount: 12500000,
      note: 'Gaji Bulanan',
      formattedAmount: '12.500.000',
    });
  });

  it('finds ghost text suffix completions for learned or known merchants', () => {
    const match = findGhostCompletion('kop', ['Kopi Susu Tetangga']);
    expect(match).toEqual({
      fullMatch: 'Kopi Susu Tetangga',
      suffix: 'i Susu Tetangga',
    });

    expect(findGhostCompletion('kopi 25000', ['Kopi Kenangan'])).toBeNull();
  });
});
