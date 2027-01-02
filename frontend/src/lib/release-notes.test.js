import { describe, it, expect } from 'vitest';
import {
  APP_VERSION,
  RELEASE_HISTORY,
  compareVersions,
  resolveStartupModal,
} from './release-notes.js';

describe('release-notes', () => {
  it('defines APP_VERSION matching newest entry without em dashes', () => {
    expect(APP_VERSION).toBe('V 04.04.003');
    expect(RELEASE_HISTORY[0].version).toBe(APP_VERSION);
    expect(RELEASE_HISTORY.length).toBeGreaterThanOrEqual(5);
    const serialized = JSON.stringify(RELEASE_HISTORY);
    expect(serialized.includes('\u2014')).toBe(false);
  });

  it('compares V XX.YY.ZZZ version tuples numerically', () => {
    expect(compareVersions('V 04.04.002', 'V 04.04.003')).toBe(-1);
    expect(compareVersions('V 04.04.001', 'V 04.04.002')).toBe(-1);
    expect(compareVersions('V 04.04.000', 'V 04.04.001')).toBe(-1);
    expect(compareVersions('V 04.03.000', 'V 04.04.000')).toBe(-1);
    expect(compareVersions('V 04.04.000', 'V 04.04.000')).toBe(0);
    expect(compareVersions('V 04.10.000', 'V 04.04.009')).toBe(1);
    expect(compareVersions('V 05.00.000', 'V 04.99.999')).toBe(1);
    expect(compareVersions('', 'V 04.04.000')).toBe(-1);
  });

  it('shows welcome modal for fresh install with no prior data', () => {
    expect(
      resolveStartupModal({
        currentVersion: 'V 04.04.000',
        lastSeenLocal: '',
        lastSeenServer: '',
        hasPriorModeOrSession: false,
        existingTxCount: 0,
        justCompletedFreshOnboarding: true,
      })
    ).toBe('welcome');

    expect(
      resolveStartupModal({
        currentVersion: 'V 04.04.000',
        lastSeenLocal: '',
        lastSeenServer: '',
        hasPriorModeOrSession: false,
        existingTxCount: 0,
        justCompletedFreshOnboarding: false,
      })
    ).toBe('welcome');
  });

  it('shows changelog for existing V 04.03.000 user without lastSeen marker', () => {
    expect(
      resolveStartupModal({
        currentVersion: 'V 04.04.000',
        lastSeenLocal: '',
        lastSeenServer: '',
        hasPriorModeOrSession: true,
        existingTxCount: 0,
        justCompletedFreshOnboarding: false,
      })
    ).toBe('changelog');

    expect(
      resolveStartupModal({
        currentVersion: 'V 04.04.000',
        lastSeenLocal: '',
        lastSeenServer: '',
        hasPriorModeOrSession: false,
        existingTxCount: 5,
        justCompletedFreshOnboarding: true,
      })
    ).toBe('changelog');
  });

  it('shows changelog on explicit version upgrade and none when already seen', () => {
    expect(
      resolveStartupModal({
        currentVersion: 'V 04.04.000',
        lastSeenLocal: 'V 04.03.000',
        lastSeenServer: '',
        hasPriorModeOrSession: true,
        existingTxCount: 12,
      })
    ).toBe('changelog');

    expect(
      resolveStartupModal({
        currentVersion: 'V 04.04.000',
        lastSeenLocal: 'V 04.04.000',
        lastSeenServer: 'V 04.03.000',
        hasPriorModeOrSession: true,
        existingTxCount: 12,
      })
    ).toBe('none');

    expect(
      resolveStartupModal({
        currentVersion: 'V 04.04.000',
        lastSeenLocal: '',
        lastSeenServer: 'V 04.04.000',
        hasPriorModeOrSession: true,
        existingTxCount: 12,
      })
    ).toBe('none');

    expect(
      resolveStartupModal({
        currentVersion: 'V 04.04.000',
        lastSeenLocal: 'V 04.05.000',
        lastSeenServer: '',
      })
    ).toBe('none');
  });
});
