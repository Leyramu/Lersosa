/**
 * Copyright(c) Live2D Inc. All rights reserved.
 *
 * Use of this source code is governed by the Live2D Open Software license
 * that can be found at https://www.live2d.com/eula/live2d-open-software-license-agreement_en.html.
 */
import { LAppGlManager } from './lappglmanager';
import { LAppLive2DManager } from './lapplive2dmanager';
import { LAppTextureManager } from './lapptexturemanager';
/**
 * Canvasに関連する操作を取りまとめるクラス
 */
export declare class LAppSubdelegate {
  /**
   * コンストラクタ
   */
  constructor();
  /**
   * デストラクタ相当の処理
   */
  release(): void;
  /**
   * APPに必要な物を初期化する。
   */
  initialize(canvas: HTMLCanvasElement): boolean;
  /**
   * Resize canvas and re-initialize view.
   */
  onResize(): void;
  private resizeObserverCallback;
  /**
   * ループ処理
   */
  update(): void;
  /**
   * シェーダーを登録する。
   */
  createShader(): WebGLProgram;
  getTextureManager(): LAppTextureManager;
  getFrameBuffer(): WebGLFramebuffer;
  getCanvas(): HTMLCanvasElement;
  getGlManager(): LAppGlManager;
  getGl(): WebGLRenderingContext | WebGL2RenderingContext;
  getLive2DManager(): LAppLive2DManager;
  /**
   * Resize the canvas to fill the screen.
   */
  private resizeCanvas;
  /**
   * マウスダウン、タッチダウンしたときに呼ばれる。
   */
  onPointBegan(pageX: number, pageY: number): void;
  /**
   * マウスポインタが動いたら呼ばれる。
   */
  onPointMoved(pageX: number, pageY: number): void;
  /**
   * クリックが終了したら呼ばれる。
   */
  onPointEnded(pageX: number, pageY: number): void;
  /**
   * タッチがキャンセルされると呼ばれる。
   */
  onTouchCancel(pageX: number, pageY: number): void;
  isContextLost(): boolean;
  private _canvas;
  /**
   * View情報
   */
  private _view;
  /**
   * テクスチャマネージャー
   */
  private _textureManager;
  private _frameBuffer;
  private _glManager;
  private _live2dManager;
  /**
   * ResizeObserver
   */
  private _resizeObserver;
  /**
   * クリックしているか
   */
  private _captured;
  private _needResize;
}
