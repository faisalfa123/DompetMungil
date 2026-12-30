import { describe, it, expect } from 'vitest';
import {
  TUTORIAL_STEPS,
  MASCOT_NPC_META,
  getMascotNpcMeta,
  computeSpotlightLayout,
} from './tutorial-steps.js';

describe('tutorial-steps', () => {
  it('defines exactly 10 steps covering all 6 application routes with zero em dashes', () => {
    expect(TUTORIAL_STEPS).toHaveLength(10);
    const routes = new Set(TUTORIAL_STEPS.map((s) => s.route));
    expect([...routes].sort()).toEqual([
      'dashboard',
      'import',
      'planning',
      'print',
      'settings',
      'transactions',
    ]);
    const serialized = JSON.stringify({ TUTORIAL_STEPS, MASCOT_NPC_META });
    expect(serialized.includes('\u2014')).toBe(false);
  });

  it('resolves mascot NPC voice with fallback for unknown or legacy ids', () => {
    expect(getMascotNpcMeta('kibo').name).toBe('Kibo Shiba');
    expect(getMascotNpcMeta('leaf').id).toBe('mochi');
    expect(getMascotNpcMeta('unknown').id).toBe('mochi');
  });

  it('places dialogue below target when there is space on desktop', () => {
    const layout = computeSpotlightLayout(
      { left: 100, top: 80, width: 600, height: 180 },
      { width: 1280, height: 800 },
      { width: 380, height: 240 }
    );
    expect(layout.spotlight).not.toBeNull();
    expect(layout.dialog.placement).toBe('bottom');
    expect(layout.dialog.top).toBeGreaterThan(layout.spotlight.top + layout.spotlight.height);
    expect(layout.dialog.left).toBeGreaterThanOrEqual(12);
    expect(layout.dialog.left + layout.dialog.width).toBeLessThanOrEqual(1268);
  });

  it('places dialogue above target when target is near the bottom edge', () => {
    const layout = computeSpotlightLayout(
      { left: 200, top: 610, width: 400, height: 100 },
      { width: 1280, height: 800 },
      { width: 380, height: 240 }
    );
    expect(layout.dialog.placement).toBe('top');
    expect(layout.dialog.top + 240).toBeLessThanOrEqual(layout.spotlight.top);
  });

  it('clamps dialogue strictly inside 390x844 mobile viewport even for tall targets', () => {
    const layout = computeSpotlightLayout(
      { left: 12, top: 90, width: 366, height: 700 },
      { width: 390, height: 844 },
      { width: 380, height: 250 }
    );
    expect(layout.dialog.width).toBeLessThanOrEqual(366);
    expect(layout.dialog.left).toBeGreaterThanOrEqual(12);
    expect(layout.dialog.left + layout.dialog.width).toBeLessThanOrEqual(378);
    expect(layout.dialog.top).toBeGreaterThanOrEqual(12);
    expect(layout.dialog.top + 250).toBeLessThanOrEqual(832);
  });

  it('centers dialogue safely when target rect is missing', () => {
    const layout = computeSpotlightLayout(null, { width: 1280, height: 800 }, { width: 380, height: 240 });
    expect(layout.spotlight).toBeNull();
    expect(layout.dialog.placement).toBe('center');
    expect(layout.dialog.left).toBe(450);
    expect(layout.dialog.top).toBe(280);
  });
});
