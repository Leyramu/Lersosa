import React from 'react';
import { describe, expect, test } from 'vite-plus/test';
import { renderToStaticMarkup } from 'react-dom/server';
import { Live2DBubble } from '../../src/features/character-assistant/components/Live2DBubble';
import { Live2DInput } from '../../src/features/character-assistant/components/Live2DInput';
import { inputActionForKey, isLive2DViewportDisabled } from '../../src/features/character-assistant/model/interaction';

describe('Live2D UI components', () => {
  test('renders a visible bubble with the provided text', () => {
    const html = renderToStaticMarkup(<Live2DBubble text="最终回答" visible />);

    expect(html).toContain('live2d-bubble-visible');
    expect(html).toContain('最终回答');
  });

  test('maps Enter to submit and Escape to close', () => {
    expect(inputActionForKey('Enter')).toBe('submit');
    expect(inputActionForKey('Escape')).toBe('close');
    expect(inputActionForKey('a')).toBeNull();
  });

  test('renders the input disabled while configuration is unavailable', () => {
    const html = renderToStaticMarkup(
      <Live2DInput
        ref={{ current: null }}
        position={{ x: 10, y: 20 }}
        value=""
        disabled
        closing={false}
        onChange={() => {}}
        onSubmit={() => {}}
        onClose={() => {}}
      />
    );

    expect(html).toContain('disabled=""');
    expect(html).toContain('API 未配置');
  });

  test('disables Live2D at the mobile breakpoint', () => {
    expect(isLive2DViewportDisabled(768)).toBe(true);
    expect(isLive2DViewportDisabled(769)).toBe(false);
  });
});
