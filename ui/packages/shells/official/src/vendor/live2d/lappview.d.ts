/**
 * Copyright(c) Live2D Inc. All rights reserved.
 *
 * Use of this source code is governed by the Live2D Open Software license
 * that can be found at https://www.live2d.com/eula/live2d-open-software-license-agreement_en.html.
 */
import { CubismMatrix44 } from './framework/math/cubismmatrix44';
import { CubismViewMatrix } from './framework/math/cubismviewmatrix';
import { TouchManager } from './touchmanager';
import { LAppSubdelegate } from './lappsubdelegate';
/**
 * 描画クラス（简化版，移除背景/齿轮精灵）
 */
export declare class LAppView {
  constructor();
  /**
   * 初期化する。
   */
  initialize(subdelegate: LAppSubdelegate): void;
  /**
   * 解放する
   */
  release(): void;
  /**
   * 描画する。
   */
  render(): void;
  /**
   * 精灵初始化（简化版，不需要背景和齿轮）
   */
  initializeSprite(): void;
  /**
   * タッチされた時に呼ばれる。
   */
  onTouchesBegan(pointX: number, pointY: number): void;
  /**
   * タッチしているときにポインタが動いたら呼ばれる。
   */
  onTouchesMoved(pointX: number, pointY: number): void;
  /**
   * タッチが終了したら呼ばれる。
   */
  onTouchesEnded(pointX: number, pointY: number): void;
  transformViewX(deviceX: number): number;
  transformViewY(deviceY: number): number;
  transformScreenX(deviceX: number): number;
  transformScreenY(deviceY: number): number;
  _touchManager: TouchManager;
  _deviceToScreen: CubismMatrix44;
  _viewMatrix: CubismViewMatrix;
  _programId: WebGLProgram;
  _changeModel: boolean;
  _isClick: boolean;
  private _subdelegate;
}
