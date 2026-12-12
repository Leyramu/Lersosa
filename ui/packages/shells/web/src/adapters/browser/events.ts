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

export function observeViewport(
    listener: (width: number) => void,
    target: Pick<Window, 'innerWidth' | 'addEventListener' | 'removeEventListener'> = window
): () => void {
    const update = () => listener(target.innerWidth);
    update();
    target.addEventListener('resize', update);
    return () => target.removeEventListener('resize', update);
}

export function browserEventTarget(): Window {
    return window;
}

export function createVideo(): HTMLVideoElement {
    return document.createElement('video');
}

export function viewport() {
    return {width: window.innerWidth, height: window.innerHeight, pixelRatio: window.devicePixelRatio || 1};
}

export function subscribeResize(listener: () => void) {
    window.addEventListener('resize', listener);
    return () => window.removeEventListener('resize', listener);
}

export function selectElement(selector: string): HTMLElement | null {
    return document.querySelector(selector);
}

export function requestFrame(listener: FrameRequestCallback): number {
    return requestAnimationFrame(listener);
}

export function cancelFrame(id: number): void {
    cancelAnimationFrame(id);
}

export function scheduleIdle(task: () => void): () => void {
    if ('requestIdleCallback' in window) {
        const id = window.requestIdleCallback(task, {timeout: 500});
        return () => window.cancelIdleCallback(id);
    }
    const id = setTimeout(task, 0);
    return () => clearTimeout(id);
}

type StaticLoader = {
    classList: { add: (name: string) => void };
    remove: () => void;
};

type TimerApi = {
    setTimeout: (callback: () => void, delay: number) => number;
    clearTimeout: (timer: number) => void;
};

const browserTimers: TimerApi = {
    setTimeout: (callback, delay) => window.setTimeout(callback, delay),
    clearTimeout: (timer) => window.clearTimeout(timer)
};

export function scheduleInitialLoaderRemoval(loader: StaticLoader | null, timers: TimerApi = browserTimers): () => void {
    if (!loader) {
        return () => undefined;
    }

    const fadeTimer = timers.setTimeout(() => {
        loader.classList.add('fade-out');
    }, 200);
    const removeTimer = timers.setTimeout(() => {
        loader.remove();
    }, 800);

    return () => {
        timers.clearTimeout(fadeTimer);
        timers.clearTimeout(removeTimer);
    };
}

export function removeInitialLoader() {
    return scheduleInitialLoaderRemoval(document.getElementById('app-initial-loader'));
}

export function observeRootStyle(listener: () => void) {
    const observer = new MutationObserver(listener);
    observer.observe(document.documentElement, {
        attributes: true,
        attributeFilter: ['class', 'style', 'data-skin', 'data-side-theme']
    });
    return () => observer.disconnect();
}

export function readRootStyle(name: string) {
    return typeof document === 'undefined' ? '' : getComputedStyle(document.documentElement).getPropertyValue(name).trim();
}
