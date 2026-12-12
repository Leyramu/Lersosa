import type { IncomingMessage, ServerResponse } from 'node:http';
import https from 'node:https';
type GatewayProxyOptions = {
    apiPrefix: string;
    apiTarget: string;
    gatewayHost?: string;
    stripApiPrefix: boolean;
    agent?: https.Agent;
};
export declare function createGatewayProxyMiddleware(options: GatewayProxyOptions): (request: IncomingMessage, response: ServerResponse, next: () => void) => void;
declare const _default: (env: import("vite").ConfigEnv) => import("vite").UserConfig;
export default _default;
