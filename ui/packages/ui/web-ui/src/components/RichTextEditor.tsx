/*
 * Copyright (c) 2026 Leyramu Group. All rights reserved.
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 *
 * This project (Lersosa), including its source code, documentation, and any associated materials, is the intellectual property of Leyramu. No part of this software may be reproduced, distributed, or transmitted in any form or by any means, including photocopying, recording, or other electronic or mechanical methods, without the prior written permission of the copyright owner, Miraitowa_zcx, except in the case of brief quotations embodied in critical reviews and certain other noncommercial uses permitted by copyright law.
 *
 * For inquiries related to licensing or usage outside the scope of this notice, please contact the copyright holder at 2038322151@qq.com.
 *
 * The author disclaims all warranties, express or implied, including but not limited to the warranties of merchantability and fitness for a particular purpose. Under no circumstances shall the author be liable for any special, incidental, indirect, or consequential damages arising from the use of this software.
 *
 * By using this project, users acknowledge and agree to abide by these terms and conditions.
 */

import { useEffect, useRef, useState } from 'react';
import type { ClipboardEvent, ReactNode } from 'react';
import { Button, Space } from 'antd';
import { BoldOutlined, ItalicOutlined, OrderedListOutlined, UnorderedListOutlined } from '@ant-design/icons';
import { useLocale } from '@lersosa/platform-web-runtime';
import {sanitizeRichTextHtml} from '../resources/lib';
import './RichTextEditor.scss';

export type RichTextCommandKey = 'bold' | 'italic' | 'unorderedList' | 'orderedList';

type CommandMeta = {
  /** 浏览器编辑命令 */
  exec: string;
  icon: ReactNode;
  /** 提示与无障碍名称的公共文案键 */
  labelKey: string;
};

const commandRegistry: Record<RichTextCommandKey, CommandMeta> = {
  bold: { exec: 'bold', icon: <BoldOutlined />, labelKey: 'components.richTextEditor.bold' },
  italic: { exec: 'italic', icon: <ItalicOutlined />, labelKey: 'components.richTextEditor.italic' },
  unorderedList: {
    exec: 'insertUnorderedList',
    icon: <UnorderedListOutlined />,
    labelKey: 'components.richTextEditor.unorderedList'
  },
  orderedList: { exec: 'insertOrderedList', icon: <OrderedListOutlined />, labelKey: 'components.richTextEditor.orderedList' }
};

const allCommands = Object.keys(commandRegistry) as RichTextCommandKey[];

type Props = {
  value: string;
  onChange?: (value: string) => void;
  /** 只读预览态：不渲染工具栏，书写区不可编辑 */
  readOnly?: boolean;
  /** 需要的工具栏命令，缺省为全部 */
  commands?: RichTextCommandKey[];
  /** 空内容占位提示，缺省使用公共文案 */
  placeholder?: string;
  /** 书写区无障碍名称，缺省使用公共文案 */
  ariaLabel?: string;
  /** 书写区最小高度（px），缺省沿用组件样式默认值 */
  minHeight?: number;
  /** 书写区最大高度（px），超出后内部滚动 */
  maxHeight?: number;
  className?: string;
};

/**
 * 富文本编辑器
 * 工具栏命令、多语言文案、占位提示与 HTML 白名单净化全部由公共层自带且不可注入，业务侧只需给 value 与 onChange；
 * 外观由同名 SCSS 管理，只读态与空态各有独立样式，编辑命令会同步按钮激活状态
 */
export const RichTextEditor = ({
  value,
  onChange,
  readOnly = false,
  commands = allCommands,
  placeholder,
  ariaLabel,
  minHeight,
  maxHeight,
  className
}: Props) => {
  const { t } = useLocale();
  const editorRef = useRef<HTMLDivElement>(null);
  // 组件自己回传过的内容：外部 value 未变时不回写 DOM，否则输入过程中光标会被重置
  const emittedRef = useRef(value);
  const [empty, setEmpty] = useState(() => !value.replace(/<[^>]*>/g, '').trim());
  const [active, setActive] = useState<RichTextCommandKey[]>([]);
  const hint = placeholder ?? t('components.richTextEditor.placeholder');

  useEffect(() => {
    const node = editorRef.current;
    if (!node || value === emittedRef.current) {
      return;
    }
    node.innerHTML = value;
    emittedRef.current = value;
    setEmpty(!node.textContent?.trim());
  }, [value]);

  // 选区落在编辑区内时同步命令按钮的激活态
  useEffect(() => {
    if (readOnly) {
      return;
    }
    const syncActive = () => {
      const node = editorRef.current;
      const selection = document.getSelection();
      if (!node || !selection?.anchorNode || !node.contains(selection.anchorNode)) {
        return;
      }
      setActive(commands.filter((key) => commandActive(commandRegistry[key].exec)));
    };
    document.addEventListener('selectionchange', syncActive);
    return () => document.removeEventListener('selectionchange', syncActive);
  }, [commands, readOnly]);

  const commit = () => {
    const node = editorRef.current;
    if (!node) {
      return;
    }
    setEmpty(!node.textContent?.trim());
    const safe = sanitizeRichTextHtml(node.innerHTML);
    emittedRef.current = safe;
    onChange?.(safe);
  };

  const run = (exec: string) => {
    editorRef.current?.focus();
    document.execCommand(exec);
    commit();
  };

  // 粘贴的 HTML 先净化再插入，避免外部文档把 style/class 灌进编辑区；纯文本沿用浏览器默认粘贴
  const paste = (event: ClipboardEvent<HTMLDivElement>) => {
    const html = event.clipboardData.getData('text/html');
    if (!html) {
      return;
    }
    event.preventDefault();
    document.execCommand('insertHTML', false, sanitizeRichTextHtml(html) || event.clipboardData.getData('text/plain'));
    commit();
  };

  const rootClassName = ['rich-text-editor', empty && 'rich-text-editor--empty', readOnly && 'rich-text-editor--readonly', className]
    .filter(Boolean)
    .join(' ');

  return (
    <div className={rootClassName}>
      {!readOnly && (
        <Space size={4} className="rich-text-editor__toolbar">
          {commands.map((key) => {
            const meta = commandRegistry[key];
            const label = t(meta.labelKey);
            return (
              <Button
                key={key}
                size="small"
                type={active.includes(key) ? 'primary' : 'default'}
                icon={meta.icon}
                title={label}
                aria-label={label}
                onMouseDown={(event) => {
                  event.preventDefault();
                  run(meta.exec);
                }}
              />
            );
          })}
        </Space>
      )}
      <div
        ref={editorRef}
        className="rich-text-editor__content"
        style={{ minHeight, maxHeight }}
        data-placeholder={hint}
        contentEditable={!readOnly}
        suppressContentEditableWarning
        role="textbox"
        aria-label={ariaLabel ?? t('components.richTextEditor.ariaLabel')}
        aria-multiline="true"
        aria-readonly={readOnly || undefined}
        onInput={commit}
        onBlur={commit}
        onPaste={readOnly ? undefined : paste}
      />
    </div>
  );
};

// 命令是否作用于当前选区；浏览器对部分命令会抛错，视为未激活
function commandActive(exec: string): boolean {
  try {
    return document.queryCommandState(exec);
  } catch {
    return false;
  }
}

export default RichTextEditor;
