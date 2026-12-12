// @ts-nocheck
/**
 * Copyright(c) Live2D Inc. All rights reserved.
 *
 * Use of this source code is governed by the Live2D Open Software license
 * that can be found at https://www.live2d.com/eula/live2d-open-software-license-agreement_en.html.
 */

import { LogLevel } from './framework/live2dcubismframework';

/**
 * Live2D 看板娘配置常量
 */

// Canvas size - auto fills container
export const CanvasSize: { width: number; height: number } | 'auto' = 'auto';

// 单个 canvas
export const CanvasNum = 1;

// 视图缩放
export const ViewScale = 1.0;
export const ViewMaxScale = 2.0;
export const ViewMinScale = 0.8;

export const ViewLogicalLeft = -1.0;
export const ViewLogicalRight = 1.0;
export const ViewLogicalBottom = -1.0;
export const ViewLogicalTop = 1.0;

export const ViewLogicalMaxLeft = -2.0;
export const ViewLogicalMaxRight = 2.0;
export const ViewLogicalMaxBottom = -2.0;
export const ViewLogicalMaxTop = 2.0;

// 模型资源路径 (public 目录下)
export const ResourcesPath = '/models/';

// 着色器路径 (public 目录下)
export const ShaderPath = '/live2d/shaders/';

// 模型定义
export const ModelDir: string[] = ['YaDianNa'];
export const ModelDirSize: number = ModelDir.length;

// 动作组
export const MotionGroupIdle = 'Idle';
export const MotionGroupTapBody = 'TapBody';

// 点击区域
export const HitAreaNameHead = 'Head';
export const HitAreaNameBody = 'Body';

// 动作优先级
export const PriorityNone = 0;
export const PriorityIdle = 1;
export const PriorityNormal = 2;
export const PriorityForce = 3;

// MOC3 一致性验证
export const MOCConsistencyValidationEnable = true;
export const MotionConsistencyValidationEnable = true;

// 日志
export const DebugLogEnable = false;
export const DebugTouchLogEnable = false;

// Framework 日志级别
export const CubismLoggingLevel: LogLevel = LogLevel.LogLevel_Off;

// 默认渲染目标尺寸
export const RenderTargetWidth = 1900;
export const RenderTargetHeight = 1000;
