// @ts-nocheck
/**
 * Copyright(c) Live2D Inc. All rights reserved.
 *
 * Use of this source code is governed by the Live2D Open Software license
 * that can be found at https://www.live2d.com/eula/live2d-open-software-license-agreement_en.html.
 */

import { LAppGlManager } from './lappglmanager';
import { fetchLive2DResource } from './resourcefetcher';

/**
 * テクスチャ管理クラス
 * 画像読み込み、管理を行うクラス。
 * [改造] 加密资源通过 fetch 解密后加载为 Blob URL
 */
export class LAppTextureManager {
  /**
   * コンストラクタ
   */
  public constructor() {
    this._textures = new Array<TextureInfo>();
    this._blobUrlCache = new Map<string, string>();
  }

  /**
   * 解放する。
   */
  public release(): void {
    for (let i = 0; i < this._textures.length; i++) {
      this._glManager.getGl().deleteTexture(this._textures[i].id);
    }
    this._textures = null;
    // 释放 Blob URL
    for (const blobUrl of this._blobUrlCache.values()) {
      URL.revokeObjectURL(blobUrl);
    }
    this._blobUrlCache.clear();
  }

  /**
   * 获取解密后的 Blob URL（带缓存）
   * fetch 请求会经过全局解密拦截器自动解密
   */
  private async getDecryptedBlobUrl(fileName: string): Promise<string> {
    if (this._blobUrlCache.has(fileName)) {
      return this._blobUrlCache.get(fileName);
    }

    const response = await fetchLive2DResource(fileName);
    const blob = await response.blob();
    const blobUrl = URL.createObjectURL(blob);
    this._blobUrlCache.set(fileName, blobUrl);
    return blobUrl;
  }

  /**
   * 画像読み込み
   *
   * @param fileName 読み込む画像ファイルパス名
   * @param usePremultiply Premult処理を有効にするか
   * @return 画像情報、読み込み失敗時はnullを返す
   */
  public createTextureFromPngFile(fileName: string, usePremultiply: boolean, callback: (textureInfo: TextureInfo) => void): void {
    // search loaded texture already
    for (let i = 0; i < this._textures.length; i++) {
      if (this._textures[i].fileName == fileName && this._textures[i].usePremultply == usePremultiply) {
        // 2回目以降はキャッシュが使用される(待ち時間なし)
        this._textures[i].img = new Image();
        this._textures[i].img.addEventListener('load', (): void => callback(this._textures[i]), {
          passive: true
        });
        // 使用缓存的 Blob URL
        const cachedUrl = this._blobUrlCache.get(fileName);
        this._textures[i].img.src = cachedUrl || fileName;
        return;
      }
    }

    // 通过 fetch 加载（会经过解密拦截器）
    this.getDecryptedBlobUrl(fileName)
      .then((blobUrl) => {
        const img = new Image();
        img.addEventListener(
          'load',
          (): void => {
            // テクスチャオブジェクトの作成
            const tex: WebGLTexture = this._glManager.getGl().createTexture();

            // テクスチャを選択
            this._glManager.getGl().bindTexture(this._glManager.getGl().TEXTURE_2D, tex);

            // テクスチャにピクセルを書き込む
            this._glManager
              .getGl()
              .texParameteri(
                this._glManager.getGl().TEXTURE_2D,
                this._glManager.getGl().TEXTURE_MIN_FILTER,
                this._glManager.getGl().LINEAR_MIPMAP_LINEAR
              );
            this._glManager
              .getGl()
              .texParameteri(this._glManager.getGl().TEXTURE_2D, this._glManager.getGl().TEXTURE_MAG_FILTER, this._glManager.getGl().LINEAR);

            // Premult処理を行わせる
            if (usePremultiply) {
              this._glManager.getGl().pixelStorei(this._glManager.getGl().UNPACK_PREMULTIPLY_ALPHA_WEBGL, 1);
            }

            // テクスチャにピクセルを書き込む
            this._glManager
              .getGl()
              .texImage2D(
                this._glManager.getGl().TEXTURE_2D,
                0,
                this._glManager.getGl().RGBA,
                this._glManager.getGl().RGBA,
                this._glManager.getGl().UNSIGNED_BYTE,
                img
              );

            // ミップマップを生成
            this._glManager.getGl().generateMipmap(this._glManager.getGl().TEXTURE_2D);

            // テクスチャをバインド
            this._glManager.getGl().bindTexture(this._glManager.getGl().TEXTURE_2D, null);

            const textureInfo: TextureInfo = new TextureInfo();
            if (textureInfo != null) {
              textureInfo.fileName = fileName;
              textureInfo.width = img.width;
              textureInfo.height = img.height;
              textureInfo.id = tex;
              textureInfo.img = img;
              textureInfo.usePremultply = usePremultiply;
              if (this._textures != null) {
                this._textures.push(textureInfo);
              }
            }

            callback(textureInfo);
          },
          { passive: true }
        );
        img.src = blobUrl;
      })
      .catch((err) => {
        console.error('[TextureManager] Failed to load:', fileName, err);
      });
  }

  /**
   * 画像の解放
   *
   * 配列に存在する画像全てを解放する。
   */
  public releaseTextures(): void {
    for (let i = 0; i < this._textures.length; i++) {
      this._glManager.getGl().deleteTexture(this._textures[i].id);
      this._textures[i] = null;
    }

    this._textures.length = 0;

    for (const blobUrl of this._blobUrlCache.values()) {
      URL.revokeObjectURL(blobUrl);
    }
    this._blobUrlCache.clear();
  }

  /**
   * 画像の解放
   *
   * 指定したテクスチャの画像を解放する。
   * @param texture 解放するテクスチャ
   */
  public releaseTextureByTexture(texture: WebGLTexture): void {
    for (let i = 0; i < this._textures.length; i++) {
      if (this._textures[i].id != texture) {
        continue;
      }

      this._glManager.getGl().deleteTexture(this._textures[i].id);
      this._textures[i] = null;
      this._textures.splice(i, 1);
      break;
    }
  }

  /**
   * 画像の解放
   *
   * 指定した名前の画像を解放する。
   * @param fileName 解放する画像ファイルパス名
   */
  public releaseTextureByFilePath(fileName: string): void {
    for (let i = 0; i < this._textures.length; i++) {
      if (this._textures[i].fileName == fileName) {
        this._glManager.getGl().deleteTexture(this._textures[i].id);
        this._textures[i] = null;
        this._textures.splice(i, 1);
        break;
      }
    }
  }

  /**
   * setter
   * @param glManager
   */
  public setGlManager(glManager: LAppGlManager): void {
    this._glManager = glManager;
  }

  _textures: Array<TextureInfo>;
  private _glManager: LAppGlManager;
  private _blobUrlCache: Map<string, string>;
}

/**
 * 画像情報構造体
 */
export class TextureInfo {
  img: HTMLImageElement; // 画像
  id: WebGLTexture = null; // テクスチャ
  width = 0; // 横幅
  height = 0; // 高さ
  usePremultply: boolean; // Premult処理を有効にするか
  fileName: string; // ファイル名
}
