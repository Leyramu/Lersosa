// @ts-nocheck
/**
 * Copyright(c) Live2D Inc. All rights reserved.
 *
 * Use of this source code is governed by the Live2D Open Software license
 * that can be found at https://www.live2d.com/eula/live2d-open-software-license-agreement_en.html.
 */

import { CubismFramework, Option } from './framework/live2dcubismframework';
import * as LAppDefine from './lappdefine';
import { LAppPal } from './lapppal';
import { LAppSubdelegate } from './lappsubdelegate';
import { LAppLive2DManager } from './lapplive2dmanager';
import { CubismWebGLOffscreenManager } from './framework/rendering/cubismoffscreenmanager';
import { CubismLogError } from './framework/utils/cubismdebug';

/**
 * Live2D 应用管理器（适配 React 组件）
 * 基于 SDK Demo 的 LAppDelegate 修改，接受外部 canvas 元素
 */
export class LAppDelegate {
  private _subdelegate: LAppSubdelegate | null = null;
  private _cubismOption: Option;
  private _running = false;
  private _animationFrameId: number | null = null;
  private _canvas: HTMLCanvasElement | null = null;

  // 事件处理函数引用
  private _onPointerDown: ((e: PointerEvent) => void) | null = null;
  private _onPointerMove: ((e: PointerEvent) => void) | null = null;
  private _onPointerUp: ((e: PointerEvent) => void) | null = null;
  private _onPointerCancel: ((e: PointerEvent) => void) | null = null;

  constructor() {
    this._cubismOption = new Option();
  }

  /**
   * 使用已有的 canvas 元素初始化 Live2D
   */
  public initialize(canvas: HTMLCanvasElement): boolean {
    this._canvas = canvas;

    // Cubism SDK 初始化
    this.initializeCubism();

    // 初始化 Subdelegate（使用外部 canvas）
    this._subdelegate = new LAppSubdelegate();
    if (!this._subdelegate.initialize(canvas)) {
      CubismLogError('Failed to initialize LAppSubdelegate');
      return false;
    }

    // 注册事件监听（绑定到 canvas 而非 document）
    this.initializeEventListener();

    return true;
  }

  /**
   * 启动渲染循环
   */
  public run(): void {
    this._running = true;

    const loop = (): void => {
      if (!this._running || !this._subdelegate) {
        return;
      }

      LAppPal.updateTime();
      this._subdelegate.update();

      this._animationFrameId = requestAnimationFrame(loop);
    };

    loop();
  }

  /**
   * 停止渲染循环并释放所有资源
   */
  public release(): void {
    this._running = false;

    if (this._animationFrameId != null) {
      cancelAnimationFrame(this._animationFrameId);
      this._animationFrameId = null;
    }

    this.releaseEventListener();

    if (this._subdelegate) {
      this._subdelegate.release();
      this._subdelegate = null;
    }

    // Cubism SDK 释放
    CubismWebGLOffscreenManager.getInstance().release();
    CubismFramework.dispose();
    CubismFramework.cleanUp();

    this._canvas = null;
  }

  /**
   * 获取 Live2D Manager
   */
  public getLive2DManager(): LAppLive2DManager | null {
    return this._subdelegate?.getLive2DManager() ?? null;
  }

  private initializeCubism(): void {
    LAppPal.updateTime();
    this._cubismOption.logFunction = LAppPal.printMessage;
    this._cubismOption.loggingLevel = LAppDefine.CubismLoggingLevel;
    CubismFramework.startUp(this._cubismOption);
    CubismFramework.initialize();
  }

  private initializeEventListener(): void {
    if (!this._canvas) return;

    this._onPointerDown = (e: PointerEvent) => {
      this._subdelegate?.onPointBegan(e.pageX, e.pageY);
    };
    this._onPointerMove = (e: PointerEvent) => {
      this._subdelegate?.onPointMoved(e.pageX, e.pageY);
    };
    this._onPointerUp = (e: PointerEvent) => {
      this._subdelegate?.onPointEnded(e.pageX, e.pageY);
    };
    this._onPointerCancel = (e: PointerEvent) => {
      this._subdelegate?.onTouchCancel(e.pageX, e.pageY);
    };

    this._canvas.addEventListener('pointerdown', this._onPointerDown, { passive: true });
    this._canvas.addEventListener('pointermove', this._onPointerMove, { passive: true });
    this._canvas.addEventListener('pointerup', this._onPointerUp, { passive: true });
    this._canvas.addEventListener('pointercancel', this._onPointerCancel, { passive: true });
  }

  private releaseEventListener(): void {
    if (!this._canvas) return;

    if (this._onPointerDown) {
      this._canvas.removeEventListener('pointerdown', this._onPointerDown);
    }
    if (this._onPointerMove) {
      this._canvas.removeEventListener('pointermove', this._onPointerMove);
    }
    if (this._onPointerUp) {
      this._canvas.removeEventListener('pointerup', this._onPointerUp);
    }
    if (this._onPointerCancel) {
      this._canvas.removeEventListener('pointercancel', this._onPointerCancel);
    }

    this._onPointerDown = null;
    this._onPointerMove = null;
    this._onPointerUp = null;
    this._onPointerCancel = null;
  }
}
