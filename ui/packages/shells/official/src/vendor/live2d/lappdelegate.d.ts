/**
 * Copyright(c) Live2D Inc. All rights reserved.
 *
 * Use of this source code is governed by the Live2D Open Software license
 * that can be found at https://www.live2d.com/eula/live2d-open-software-license-agreement_en.html.
 */
import { LAppLive2DManager } from './lapplive2dmanager';
/**
 * Live2D 应用管理器（适配 React 组件）
 * 基于 SDK Demo 的 LAppDelegate 修改，接受外部 canvas 元素
 */
export declare class LAppDelegate {
  private _subdelegate;
  private _cubismOption;
  private _running;
  private _animationFrameId;
  private _canvas;
  private _onPointerDown;
  private _onPointerMove;
  private _onPointerUp;
  private _onPointerCancel;
  constructor();
  /**
   * 使用已有的 canvas 元素初始化 Live2D
   */
  initialize(canvas: HTMLCanvasElement): boolean;
  /**
   * 启动渲染循环
   */
  run(): void;
  /**
   * 停止渲染循环并释放所有资源
   */
  release(): void;
  /**
   * 获取 Live2D Manager
   */
  getLive2DManager(): LAppLive2DManager | null;
  private initializeCubism;
  private initializeEventListener;
  private releaseEventListener;
}
