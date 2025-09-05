// RPC 客户端配置
const RPC_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8765';

// RPC 请求类型
interface SetRequest {
  key: string;
  value: string;
}

interface SetResponse {
  success: boolean;
  message: string;
}

interface GetRequest {
  key: string;
}

interface GetResponse {
  found: boolean;
  value: string;
  message: string;
}

// RPC 客户端类
export class RPCClient {
  private baseUrl: string;

  constructor(baseUrl: string = RPC_BASE_URL) {
    this.baseUrl = baseUrl;
  }

  // 设置键值对
  async set(key: string, value: string): Promise<SetResponse> {
    const request: SetRequest = { key, value };
    
    const response = await fetch(`${this.baseUrl}/kvstore.v1.KVStoreService/Set`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Connect-Protocol-Version': '1',
      },
      body: JSON.stringify(request),
    });

    if (!response.ok) {
      const errorText = await response.text();
      throw new Error(`RPC Set failed: ${response.status} - ${errorText}`);
    }

    return await response.json();
  }

  // 获取键对应的值
  async get(key: string): Promise<GetResponse> {
    const request: GetRequest = { key };
    
    const response = await fetch(`${this.baseUrl}/kvstore.v1.KVStoreService/Get`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Connect-Protocol-Version': '1',
      },
      body: JSON.stringify(request),
    });

    if (!response.ok) {
      const errorText = await response.text();
      throw new Error(`RPC Get failed: ${response.status} - ${errorText}`);
    }

    return await response.json();
  }

  // 获取服务统计信息
  async getStats(): Promise<any> {
    const response = await fetch(`${this.baseUrl}/stats`, {
      method: 'GET',
      headers: {
        'Content-Type': 'application/json',
      },
    });

    if (!response.ok) {
      const errorText = await response.text();
      throw new Error(`Stats request failed: ${response.status} - ${errorText}`);
    }

    return await response.json();
  }

  // 健康检查
  async healthCheck(): Promise<any> {
    const response = await fetch(`${this.baseUrl}/health`, {
      method: 'GET',
      headers: {
        'Content-Type': 'application/json',
      },
    });

    if (!response.ok) {
      const errorText = await response.text();
      throw new Error(`Health check failed: ${response.status} - ${errorText}`);
    }

    return await response.json();
  }

  // 获取所有键
  async getKeys(): Promise<{keys: string[], count: number}> {
    const response = await fetch(`${this.baseUrl}/keys`, {
      method: 'GET',
      headers: {
        'Content-Type': 'application/json',
      },
    });

    if (!response.ok) {
      const errorText = await response.text();
      throw new Error(`Get keys failed: ${response.status} - ${errorText}`);
    }

    return await response.json();
  }

  // 批量设置键值对
  async batchSet(keyValues: Record<string, string>): Promise<SetResponse[]> {
    const promises = Object.entries(keyValues).map(([key, value]) => 
      this.set(key, value)
    );
    
    return Promise.all(promises);
  }

  // 批量获取键值对
  async batchGet(keys: string[]): Promise<Record<string, string>> {
    const promises = keys.map(key => this.get(key));
    const responses = await Promise.all(promises);
    
    const result: Record<string, string> = {};
    keys.forEach((key, index) => {
      if (responses[index].found) {
        result[key] = responses[index].value;
      }
    });
    
    return result;
  }
}

// 导出默认实例
export const rpcClient = new RPCClient();

// 兼容性导出（保持向后兼容）
export const apiClient = {
  set: (key: string, value: string) => rpcClient.set(key, value),
  get: (key: string) => rpcClient.get(key),
};
