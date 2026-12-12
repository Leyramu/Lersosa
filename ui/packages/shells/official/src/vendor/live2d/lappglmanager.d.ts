/**
 * Copyright(c) Live2D Inc. All rights reserved.
 *
 * Use of this source code is governed by the Live2D Open Software license
 * that can be found at https://www.live2d.com/eula/live2d-open-software-license-agreement_en.html.
 */
/**
 * Cubism SDKのサンプルで使用するWebGLを管理するクラス
 */
export declare class LAppGlManager {
  constructor();
  initialize(canvas: HTMLCanvasElement): boolean;
  /**
   * 解放する。
   */
  release(): void;
  getGl(): WebGLRenderingContext | WebGL2RenderingContext;
  private _gl;
}
