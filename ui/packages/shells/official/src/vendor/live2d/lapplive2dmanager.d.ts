/**
 * Copyright(c) Live2D Inc. All rights reserved.
 *
 * Use of this source code is governed by the Live2D Open Software license
 * that can be found at https://www.live2d.com/eula/live2d-open-software-license-agreement_en.html.
 */
import { CubismMatrix44 } from './framework/math/cubismmatrix44';
import { ACubismMotion } from './framework/motion/acubismmotion';
import { LAppModel } from './lappmodel';
import { LAppSubdelegate } from './lappsubdelegate';
/**
 * サンプルアプリケーションにおいてCubismModelを管理するクラス
 * モデル生成と破棄、タップイベントの処理、モデル切り替えを行う。
 */
export declare class LAppLive2DManager {
  /**
   * 現在のシーンで保持しているすべてのモデルを解放する
   */
  private releaseAllModel;
  setOffscreenSize(width: number, height: number): void;
  /**
   * 画面をドラッグした時の処理
   *
   * @param x 画面のX座標
   * @param y 画面のY座標
   */
  onDrag(x: number, y: number): void;
  /**
   * 画面をタップした時の処理
   *
   * @param x 画面のX座標
   * @param y 画面のY座標
   */
  onTap(x: number, y: number): void;
  /**
   * 画面を更新するときの処理
   * モデルの更新処理及び描画処理を行う
   */
  onUpdate(): void;
  /**
   * 次のシーンに切りかえる
   * サンプルアプリケーションではモデルセットの切り替えを行う。
   */
  nextScene(): void;
  /**
   * シーンを切り替える
   * サンプルアプリケーションではモデルセットの切り替えを行う。
   * @param index
   */
  private changeScene;
  setViewMatrix(m: CubismMatrix44): void;
  /**
   * モデルの追加
   */
  addModel(sceneIndex?: number): void;
  /**
   * コンストラクタ
   */
  constructor();
  /**
   * 解放する。
   */
  release(): void;
  /**
   * 初期化する。
   * @param subdelegate
   */
  initialize(subdelegate: LAppSubdelegate): void;
  /**
   * 自身が所属するSubdelegate
   */
  private _subdelegate;
  _viewMatrix: CubismMatrix44;
  _models: Array<LAppModel>;
  private _sceneIndex;
  beganMotion: (self: ACubismMotion) => void;
  finishedMotion: (self: ACubismMotion) => void;
}
