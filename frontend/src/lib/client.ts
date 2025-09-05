// API 客户端配置
const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8765';

// 通用 API 响应类型
interface ApiResponse<T = any> {
  success?: boolean;
  found?: boolean;
  value?: string;
  message: string;
  data?: T;
}

// API 客户端类
export class ApiClient {
  private baseUrl: string;

  constructor(baseUrl: string = API_BASE_URL) {
    this.baseUrl = baseUrl;
  }

  // 设置键值对
  async set(key: string, value: string): Promise<ApiResponse> {
    const formData = new FormData();
    formData.append('key', key);
    formData.append('value', value);

    const response = await fetch(`${this.baseUrl}/set`, {
      method: 'POST',
      body: formData,
    });

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    return await response.json();
  }

  // 获取键对应的值
  async get(key: string): Promise<ApiResponse> {
    const formData = new FormData();
    formData.append('key', key);

    const response = await fetch(`${this.baseUrl}/get`, {
      method: 'POST',
      body: formData,
    });

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    return await response.json();
  }
}

// 导出默认实例
export const apiClient = new ApiClient();
