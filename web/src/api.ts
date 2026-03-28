import axios from 'axios';

const api = axios.create({
  baseURL: 'http://localhost:8081/v1',
  timeout: 5000,
  headers: {
    'Content-Type': 'application/json',
  },
});

export interface ModuleInfo {
  id: string;
  name: string;
  disf_name: string;
  service_name: string;
  chibi_id: string;
  protocol: number;
  status: number;
  odin_name: string;
  description: string;
  port: number;
}

export interface InterfaceInfo {
  id: string;
  url: string;
  method: string;
  name: string;
  module_id: string;
  headers: string;
  status: number;
  request: string;
  response: string;
}

export interface MockRule {
  req_rule: {
    id: string;
    name: string;
    rule_details: string;
    status: number;
    resp_id: string;
    template_id: string;
  };
  resp_rule: {
    id: string;
    status_code: number;
    delay: number;
    resp: string;
    status: number;
    name: string;
    type: number; // 0: JSON, 1: Python
  };
}

export interface DataTemplate {
  id: string;
  name: string;
  interface_id: string;
  data: string;
  status: number;
  description: string;
}

export const moduleApi = {
  create: (data: any) => api.post('/module', data),
  list: (params?: { name?: string }) => api.get('/modules', { params }),
};

export const interfaceApi = {
  create: (moduleId: string, data: any) => api.post(`/module/${moduleId}/interface`, data),
  list: (moduleId: string) => api.get(`/module/${moduleId}/interfaces`),
};

export const ruleApi = {
  create: (interfaceId: string, data: any) => api.post(`/interface/${interfaceId}/mockrule`, data),
  update: (interfaceId: string, data: any) => api.post(`/interface/${interfaceId}/mockrule`, data), // Backend uses CreateMockRule for both
  delete: (interfaceId: string, reqRuleId: string) => api.delete(`/interface/${interfaceId}/mockrule/${reqRuleId}`),
  list: (interfaceId: string) => api.get(`/interface/${interfaceId}/mockrules`),
};

export const templateApi = {
  create: (interfaceId: string, data: any) => api.post(`/interface/${interfaceId}/template`, data),
  list: (interfaceId: string) => api.get(`/interface/${interfaceId}/templates`),
  delete: (interfaceId: string, templateId: string) => api.delete(`/interface/${interfaceId}/template/${templateId}`),
};

export default api;
