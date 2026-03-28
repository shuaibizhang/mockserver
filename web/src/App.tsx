import React, { useState, useEffect } from 'react';
import { 
  Plus, 
  ChevronRight, 
  ChevronDown, 
  Settings, 
  FileJson,
  X,
  Server,
  Globe,
  Edit,
  Trash2,
  Power,
  Bug,
  Play,
  AlertCircle,
  CheckCircle2,
  Copy
} from 'lucide-react';
import Editor, { loader } from '@monaco-editor/react';
import api, { moduleApi, interfaceApi, ruleApi, templateApi } from './api';
import type { ModuleInfo, InterfaceInfo, MockRule, DataTemplate } from './api';
import RunpyDebug from './pages/RunpyDebug';

// 配置 Monaco Editor 使用国内高速镜像，解决加载慢的问题
loader.config({
  paths: {
    vs: 'https://lib.baomitu.com/monaco-editor/0.43.0/min/vs'
  }
});

// --- Modals ---

const Modal = ({ title, onClose, children }: { title: string, onClose: () => void, children: React.ReactNode }) => (
  <div className="modal-overlay" onClick={onClose}>
    <div className="modal-content" onClick={e => e.stopPropagation()}>
      <div className="modal-header">
        <h3 className="modal-title">{title}</h3>
        <button className="add-btn" onClick={onClose}><X size={18} /></button>
      </div>
      {children}
    </div>
  </div>
);

const CreateModuleModal = ({ onClose, onSuccess }: { onClose: () => void, onSuccess: () => void }) => {
  const [name, setName] = useState('');
  const [serviceName, setServiceName] = useState('');

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await moduleApi.create({ 
        module: { name, service_name: serviceName },
        user: 'admin'
      });
      onSuccess();
      onClose();
    } catch (err) {
      alert('创建失败');
    }
  };

  return (
    <Modal title="创建新模块" onClose={onClose}>
      <form onSubmit={handleSubmit}>
        <div className="form-group">
          <label className="form-label">模块名称</label>
          <input className="form-input" value={name} onChange={e => setName(e.target.value)} placeholder="例如: 用户中心" required />
        </div>
        <div className="form-group">
          <label className="form-label">服务名称 (ServiceName)</label>
          <input className="form-input" value={serviceName} onChange={e => setServiceName(e.target.value)} placeholder="例如: user.service.auth" required />
        </div>
        <div className="modal-footer">
          <button type="button" className="btn btn-secondary" onClick={onClose}>取消</button>
          <button type="submit" className="btn btn-primary">创建</button>
        </div>
      </form>
    </Modal>
  );
};

const CreateInterfaceModal = ({ moduleId, onClose, onSuccess }: { moduleId: string, onClose: () => void, onSuccess: () => void }) => {
  const [name, setName] = useState('');
  const [url, setUrl] = useState('');
  const [method, setMethod] = useState('GET');

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await interfaceApi.create(moduleId, { 
        interface: { name, url, method, module_id: moduleId },
        user: 'admin'
      });
      onSuccess();
      onClose();
    } catch (err) {
      alert('创建失败');
    }
  };

  return (
    <Modal title="创建新接口" onClose={onClose}>
      <form onSubmit={handleSubmit}>
        <div className="form-group">
          <label className="form-label">接口名称</label>
          <input className="form-input" value={name} onChange={e => setName(e.target.value)} placeholder="例如: 获取用户信息" required />
        </div>
        <div className="form-group">
          <label className="form-label">接口 URL</label>
          <input className="form-input" value={url} onChange={e => setUrl(e.target.value)} placeholder="例如: /api/v1/user/info" required />
        </div>
        <div className="form-group">
          <label className="form-label">请求方法</label>
          <select className="form-input" value={method} onChange={e => setMethod(e.target.value)}>
            {['GET', 'POST', 'PUT', 'DELETE', 'PATCH'].map(m => <option key={m} value={m}>{m}</option>)}
          </select>
        </div>
        <div className="modal-footer">
          <button type="button" className="btn btn-secondary" onClick={onClose}>取消</button>
          <button type="submit" className="btn btn-primary">创建</button>
        </div>
      </form>
    </Modal>
  );
};

const CreateRuleModal = ({ interfaceId, initialData, onClose, onSuccess }: { interfaceId: string, initialData?: MockRule, onClose: () => void, onSuccess: () => void }) => {
  const isEdit = !!initialData;
  const [name, setName] = useState(initialData?.req_rule.name || '');
  
  // Parse existing rule details if editing
  const initialDetails = initialData?.req_rule.rule_details ? JSON.parse(initialData.req_rule.rule_details) : null;
  
  const [tracePath, setTracePath] = useState(initialDetails?.trace?.json_path || '');
  const [traceValue, setTraceValue] = useState(initialDetails?.trace?.match_value || '');
  const [callerPath, setCallerPath] = useState(initialDetails?.caller?.json_path || '');
  const [callerValue, setCallerValue] = useState(initialDetails?.caller?.match_value || '');
  
  const [headers, setHeaders] = useState(initialDetails?.headers?.length > 0 ? initialDetails.headers : [{ jsonPath: '', comparison: '=', value: '' }]);
  const [bodyRules, setBodyRules] = useState(initialDetails?.body?.length > 0 ? initialDetails.body : [{ jsonPath: '', comparison: '=', value: '' }]);
  
  const [resp, setResp] = useState(initialData?.resp_rule.resp || '{\n  "code": 0,\n  "message": "success",\n  "data": {}\n}');
  const [statusCode, setStatusCode] = useState(initialData?.resp_rule.status_code || 200);
  const [delay, setDelay] = useState(initialData?.resp_rule.delay || 0);
  const [respType, setRespType] = useState(initialData?.resp_rule.type || 0); // 0: JSON, 1: Python
  const [templateId, setTemplateId] = useState(initialData?.req_rule.template_id || '');
  const [templates, setTemplates] = useState<DataTemplate[]>([]);
  const [showTemplateContent, setShowTemplateContent] = useState(false);

  const pythonTemplate = `import json

def DoAction(req, resp):
    """
    用户自定义接口的响应数据
    :param : req 接口的请求参数
    :param : resp 接口的数据模板参数
    :return: res 接口最终返回的响应数据
    """
    res = {}
    return json.dumps(res)`;

  useEffect(() => {
    templateApi.list(interfaceId).then((res: any) => {
      const list = res.data.templates || [];
      setTemplates(list.filter((t: any) => t.status !== 2));
    });
  }, [interfaceId]);

  // 获取当前选中的模板内容
  const selectedTemplate = templates.find(t => String(t.id) === String(templateId));

  // 当响应类型切换时，自动填充默认内容
  const handleTypeChange = (type: number) => {
    setRespType(type);
    if (type === 1) {
      if (!resp || resp === '{\n  "code": 0,\n  "message": "success",\n  "data": {}\n}') {
        setResp(pythonTemplate);
      }
    } else {
      if (resp === pythonTemplate) {
        setResp('{\n  "code": 0,\n  "message": "success",\n  "data": {}\n}');
      }
    }
  };

  const addHeader = () => setHeaders([...headers, { jsonPath: '', comparison: '=', value: '' }]);
  const addBodyRule = () => setBodyRules([...bodyRules, { jsonPath: '', comparison: '=', value: '' }]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const ruleDetails = {
      trace: { json_path: tracePath, match_value: traceValue },
      caller: { json_path: callerPath, match_value: callerValue },
      headers: headers.filter((h: any) => h.jsonPath),
      body: bodyRules.filter((b: any) => b.jsonPath)
    };

    try {
      const payload = {
        req_rule: { 
          id: Number(initialData?.req_rule.id || 0),
          name, 
          rule_details: JSON.stringify(ruleDetails), 
          interface_id: Number(interfaceId),
          template_id: Number(respType === 1 ? templateId : 0),
          status: initialData?.req_rule.status || 0
        },
        resp_rule: { 
          id: Number(initialData?.resp_rule.id || 0),
          resp, 
          status_code: statusCode, 
          delay: delay,
          type: respType,
          name: name + "_resp", 
          interface_id: Number(interfaceId),
          status: initialData?.resp_rule.status || 0
        },
        user: 'admin'
      };

      if (isEdit) {
        await ruleApi.update(interfaceId, payload);
      } else {
        await ruleApi.create(interfaceId, payload);
      }
      onSuccess();
      onClose();
    } catch (err) {
      alert(isEdit ? '更新失败' : '创建失败');
    }
  };

  return (
    <Modal title={isEdit ? "编辑 Mock 规则" : "添加 Mock 规则"} onClose={onClose}>
      <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '20px', maxHeight: '80vh', overflowY: 'auto', padding: '4px' }}>
        <div className="form-group">
          <label className="form-label">规则名称</label>
          <input className="form-input" value={name} onChange={e => setName(e.target.value)} placeholder="例如: 成功响应" required />
        </div>

        {/* ... (请求特征配置部分保持不变) */}
        <div style={{ padding: '16px', background: 'var(--card-bg)', borderRadius: '8px', border: '1px solid var(--border-color)' }}>
          <h4 style={{ marginBottom: '12px', fontSize: '14px', fontWeight: '600', color: 'var(--text-main)' }}>1. 请求特征配置 (Req Rule)</h4>
          
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '12px', marginBottom: '16px' }}>
            <div className="form-group">
              <label className="form-label">Trace JSONPath</label>
              <input className="form-input" value={tracePath} onChange={e => setTracePath(e.target.value)} placeholder="$.trace_id" />
            </div>
            <div className="form-group">
              <label className="form-label">匹配 Trace 值</label>
              <input className="form-input" value={traceValue} onChange={e => setTraceValue(e.target.value)} placeholder="12345" />
            </div>
          </div>

          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '12px', marginBottom: '16px' }}>
            <div className="form-group">
              <label className="form-label">Caller JSONPath</label>
              <input className="form-input" value={callerPath} onChange={e => setCallerPath(e.target.value)} placeholder="$.caller" />
            </div>
            <div className="form-group">
              <label className="form-label">匹配 Caller 值</label>
              <input className="form-input" value={callerValue} onChange={e => setCallerValue(e.target.value)} placeholder="user-service" />
            </div>
          </div>

          <div style={{ marginBottom: '16px' }}>
            <label className="form-label" style={{ display: 'flex', justifyContent: 'space-between' }}>
              Headers 匹配规则
              <button type="button" className="btn btn-secondary" style={{ padding: '2px 8px', fontSize: '12px' }} onClick={addHeader}>+ 添加</button>
            </label>
            {headers.map((h: any, i: number) => (
              <div key={i} style={{ display: 'grid', gridTemplateColumns: '1fr 80px 1fr', gap: '8px', marginBottom: '8px' }}>
                <input className="form-input" value={h.jsonPath} onChange={e => {
                  const newHeaders = [...headers];
                  newHeaders[i].jsonPath = e.target.value;
                  setHeaders(newHeaders);
                }} placeholder="JSONPath" />
                <select className="form-input" value={h.comparison} onChange={e => {
                  const newHeaders = [...headers];
                  newHeaders[i].comparison = e.target.value;
                  setHeaders(newHeaders);
                }}>
                  <option value="=">=</option>
                  <option value="!=">!=</option>
                  <option value="contains">包含</option>
                </select>
                <input className="form-input" value={h.value} onChange={e => {
                  const newHeaders = [...headers];
                  newHeaders[i].value = e.target.value;
                  setHeaders(newHeaders);
                }} placeholder="匹配值" />
              </div>
            ))}
          </div>

          <div>
            <label className="form-label" style={{ display: 'flex', justifyContent: 'space-between' }}>
              Body 匹配规则
              <button type="button" className="btn btn-secondary" style={{ padding: '2px 8px', fontSize: '12px' }} onClick={addBodyRule}>+ 添加</button>
            </label>
            {bodyRules.map((b: any, i: number) => (
              <div key={i} style={{ display: 'grid', gridTemplateColumns: '1fr 80px 1fr', gap: '8px', marginBottom: '8px' }}>
                <input className="form-input" value={b.jsonPath} onChange={e => {
                  const newRules = [...bodyRules];
                  newRules[i].jsonPath = e.target.value;
                  setBodyRules(newRules);
                }} placeholder="JSONPath" />
                <select className="form-input" value={b.comparison} onChange={e => {
                  const newRules = [...bodyRules];
                  newRules[i].comparison = e.target.value;
                  setBodyRules(newRules);
                }}>
                  <option value="=">=</option>
                  <option value="!=">!=</option>
                  <option value="contains">包含</option>
                  <option value="regex">正则</option>
                </select>
                <input className="form-input" value={b.value} onChange={e => {
                  const newRules = [...bodyRules];
                  newRules[i].value = e.target.value;
                  setBodyRules(newRules);
                }} placeholder="匹配值" />
              </div>
            ))}
          </div>
        </div>

        <div style={{ padding: '16px', background: 'rgba(16, 185, 129, 0.05)', borderRadius: '8px', border: '1px solid rgba(16, 185, 129, 0.2)' }}>
          <h4 style={{ marginBottom: '12px', fontSize: '14px', fontWeight: '600', color: 'var(--success-color)' }}>2. 响应规则配置 (Resp Rule)</h4>
          
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '12px', marginBottom: '16px' }}>
            <div className="form-group">
              <label className="form-label">HTTP 状态码</label>
              <input type="number" className="form-input" value={statusCode} onChange={e => setStatusCode(Number(e.target.value))} required />
            </div>
            <div className="form-group">
              <label className="form-label">响应延时 (ms)</label>
              <input type="number" className="form-input" value={delay} onChange={e => setDelay(Number(e.target.value))} placeholder="0" />
            </div>
          </div>

          <div className="form-group">
            <label className="form-label">响应规则类型</label>
            <div style={{ display: 'flex', gap: '12px' }}>
              <label style={{ display: 'flex', alignItems: 'center', gap: '6px', fontSize: '14px', cursor: 'pointer' }}>
                <input type="radio" checked={respType === 0} onChange={() => handleTypeChange(0)} /> JSON
              </label>
              <label style={{ display: 'flex', alignItems: 'center', gap: '6px', fontSize: '14px', cursor: 'pointer' }}>
                <input type="radio" checked={respType === 1} onChange={() => handleTypeChange(1)} /> Python 脚本
              </label>
            </div>
          </div>

          {respType === 1 && (
            <div className="form-group">
              <label className="form-label">关联数据模板</label>
              <div style={{ display: 'flex', flexDirection: 'column', gap: '8px' }}>
                <select className="form-input" value={templateId} onChange={e => setTemplateId(e.target.value)} required>
                  <option value="">请选择模板...</option>
                  {templates.map(t => (
                    <option key={t.id} value={t.id}>{t.name}</option>
                  ))}
                </select>
                
                {selectedTemplate && (
                  <div style={{ border: '1px solid rgba(16, 185, 129, 0.2)', borderRadius: '6px', background: 'rgba(16, 185, 129, 0.05)', overflow: 'hidden' }}>
                    <div 
                      style={{ padding: '8px 12px', display: 'flex', alignItems: 'center', justifyContent: 'space-between', cursor: 'pointer', userSelect: 'none' }}
                      onClick={() => setShowTemplateContent(!showTemplateContent)}
                    >
                      <div style={{ display: 'flex', alignItems: 'center', gap: '6px', fontSize: '13px', color: 'var(--success-color)', fontWeight: '500' }}>
                        {showTemplateContent ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
                        <span>查看模板数据 (对应脚本 resp 参数)</span>
                      </div>
                      <span style={{ fontSize: '12px', color: 'var(--success-color)' }}>JSON</span>
                    </div>
                    {showTemplateContent && (
                      <div style={{ padding: '0 12px 12px 12px', borderTop: '1px solid rgba(16, 185, 129, 0.2)' }}>
                        <pre style={{ 
                          margin: '8px 0 0 0', 
                          padding: '8px', 
                          background: 'var(--bg-color)', 
                          borderRadius: '4px', 
                          fontSize: '12px', 
                          maxHeight: '150px', 
                          overflowY: 'auto',
                          border: '1px solid var(--border-color)',
                          color: 'var(--text-main)'
                        }}>
                          {selectedTemplate.data}
                        </pre>
                      </div>
                    )}
                  </div>
                )}
              </div>
            </div>
          )}

          <div className="form-group">
            <label className="form-label">{respType === 0 ? '响应内容 (JSON)' : 'Python 脚本内容'}</label>
            <div style={{ border: '1px solid var(--border-color)', borderRadius: '6px', overflow: 'hidden' }}>
              <Editor
                height="240px"
                language={respType === 0 ? 'json' : 'python'}
                theme="vs-dark"
                value={resp}
                onChange={(value) => setResp(value || '')}
                loading={<div style={{ padding: '20px', color: 'var(--text-muted)', fontSize: '13px' }}>正在从 CDN 加载编辑器核心...</div>}
                options={{
                  minimap: { enabled: false },
                  fontSize: 13,
                  scrollBeyondLastLine: false,
                  automaticLayout: true,
                  tabSize: 2,
                }}
              />
            </div>
          </div>
        </div>

        <div className="modal-footer">
          <button type="button" className="btn btn-secondary" onClick={onClose}>取消</button>
          <button type="submit" className="btn btn-primary">提交规则</button>
        </div>
      </form>
    </Modal>
  );
};

const DebugModal = ({ 
  templates, 
  initialConfig, 
  onClose 
}: { 
  templates: DataTemplate[], 
  initialConfig: { script: string, templateId?: string },
  onClose: () => void 
}) => {
  const [script, setScript] = useState(initialConfig.script);
  const [templateId, setTemplateId] = useState(initialConfig.templateId || '');
  const [reqData, setReqData] = useState('{\n  "param1": "value1"\n}');
  const [extraData, setExtraData] = useState('{\n  "user_id": "123"\n}');
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<any>(null);
  const [error, setError] = useState<string | null>(null);
  const [activeRightTab, setActiveRightTab] = useState<'config' | 'result'>('config');

  const selectedTemplate = templates.find(t => String(t.id) === String(templateId));

  const getDisplayResult = () => {
    if (result === null || result === undefined) return { value: '', language: 'text' };
    
    // 如果是对象，直接转 JSON
    if (typeof result === 'object') {
      return { value: JSON.stringify(result, null, 2), language: 'json' };
    }

    // 如果是字符串，尝试解析是否为 JSON
    if (typeof result === 'string') {
      try {
        const parsed = JSON.parse(result);
        if (typeof parsed === 'object' && parsed !== null) {
          return { value: JSON.stringify(parsed, null, 2), language: 'json' };
        }
      } catch (e) {
        // 解析失败则当普通文本处理
      }
      return { value: result, language: 'text' };
    }

    return { value: String(result), language: 'text' };
  };

  const displayResult = getDisplayResult();

  const formatJson = (data: string, setter: (v: string) => void) => {
    try {
      const parsed = JSON.parse(data);
      setter(JSON.stringify(parsed, null, 2));
    } catch (e) {
      alert('JSON 格式错误，无法格式化');
    }
  };

  const handleRun = async () => {
    setLoading(true);
    setError(null);
    setResult(null);
    setActiveRightTab('result'); // 运行即切换到结果页看状态
    try {
      let reqObj, extraObj, respObj;
      try { reqObj = JSON.parse(reqData); } catch (e) { throw new Error('请求数据 JSON 格式错误'); }
      try { extraObj = JSON.parse(extraData); } catch (e) { throw new Error('Extra 数据 JSON 格式错误'); }
      
      respObj = {};
      if (selectedTemplate) {
        try { respObj = JSON.parse(selectedTemplate.data); } catch (e) { throw new Error('选中模板 JSON 格式错误'); }
      }

      // 组装全量脚本用于后端执行
      const fullScript = `import json\n\n${script}\n\nreq_data = ${JSON.stringify(reqObj, null, 4)}\nresp_template = ${JSON.stringify(respObj, null, 4)}\nextra = ${JSON.stringify(extraObj, null, 4)}\n\nif __name__ == "__main__":\n    print(DoAction(req_data, resp_template))`;

      const response = await api.post('/debug/runpy', {
        script: fullScript,
        req_data: JSON.stringify(reqObj),
        resp_template: JSON.stringify(respObj),
        extra: JSON.stringify(extraObj)
      });
      console.log('Debug response data:', response.data);
      // grpc gateway 返回的 result 可能是 json 字符串
      let parsedResult = response.data.result;
      try {
        if (typeof response.data.result === 'string') {
          parsedResult = JSON.parse(response.data.result);
        }
      } catch (e) {}
      setResult(parsedResult);
    } catch (err: any) {
      console.error('Debug run error:', err);
      const errorMsg = err.response?.data?.error || err.response?.data?.message || err.message || '运行失败';
      setError(errorMsg);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="modal-overlay" onClick={onClose} style={{ zIndex: 1100, backgroundColor: 'rgba(0, 0, 0, 0.7)', backdropFilter: 'blur(4px)' }}>
      <div className="modal-content" onClick={e => e.stopPropagation()} style={{ 
        width: '90%', maxWidth: '1200px', height: '90vh', display: 'flex', flexDirection: 'column',
        backgroundColor: 'var(--card-bg)', color: 'var(--text-main)', borderRadius: '12px', border: '1px solid var(--border-color)',
        boxShadow: '0 25px 50px -12px rgba(0, 0, 0, 0.5)'
      }}>
        <div className="modal-header" style={{ borderBottom: '1px solid var(--border-color)', padding: '16px 24px', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <h3 className="modal-title" style={{ margin: 0, color: 'var(--text-main)', fontSize: '18px', fontWeight: '500', display: 'flex', alignItems: 'center', gap: '8px' }}>
            <span style={{ color: 'var(--primary-color)' }}>Python</span> 脚本实时调试 <span style={{ fontSize: '13px', color: 'var(--text-muted)', fontWeight: 'normal' }}>(不存入数据库)</span>
          </h3>
          <button onClick={onClose} style={{ background: 'none', border: 'none', color: 'var(--text-muted)', cursor: 'pointer', padding: '4px', display: 'flex', alignItems: 'center', borderRadius: '4px', transition: 'background 0.2s' }} onMouseOver={e => e.currentTarget.style.background = 'rgba(255, 255, 255, 0.1)'} onMouseOut={e => e.currentTarget.style.background = 'none'}><X size={20} /></button>
        </div>
        
        <div style={{ flex: 1, overflow: 'hidden', padding: '20px 24px', display: 'flex', gap: '24px' }}>
          <div style={{ flex: 1.5, display: 'flex', flexDirection: 'column' }}>
            <div style={{ flex: 1, display: 'flex', flexDirection: 'column' }}>
              <label style={{ fontSize: '13px', color: 'var(--text-muted)', marginBottom: '8px', fontWeight: '500' }}>Python 脚本 (DoAction)</label>
              <div style={{ flex: 1, border: '1px solid var(--border-color)', borderRadius: '8px', overflow: 'hidden', backgroundColor: 'var(--bg-color)' }}>
                <Editor height="100%" defaultLanguage="python" theme="vs-dark" value={script} onChange={v => setScript(v || '')} options={{ minimap: { enabled: false }, fontSize: 13, padding: { top: 16 } }} />
              </div>
            </div>
          </div>
          
          <div style={{ flex: 1, display: 'flex', flexDirection: 'column', gap: '16px', borderLeft: '1px solid var(--border-color)', paddingLeft: '24px' }}>
            <div style={{ display: 'flex', gap: '16px', borderBottom: '1px solid var(--border-color)', marginBottom: '4px' }}>
              <button 
                onClick={() => setActiveRightTab('config')}
                style={{ padding: '8px 4px', cursor: 'pointer', border: 'none', background: 'none', borderBottom: activeRightTab === 'config' ? '2px solid var(--primary-color)' : '2px solid transparent', color: activeRightTab === 'config' ? 'var(--primary-color)' : 'var(--text-muted)', fontWeight: '500', fontSize: '14px', transition: 'color 0.2s' }}
              >
                配置参数
              </button>
              <button 
                onClick={() => setActiveRightTab('result')}
                style={{ padding: '8px 4px', cursor: 'pointer', border: 'none', background: 'none', borderBottom: activeRightTab === 'result' ? '2px solid var(--primary-color)' : '2px solid transparent', color: activeRightTab === 'result' ? 'var(--primary-color)' : 'var(--text-muted)', fontWeight: '500', fontSize: '14px', transition: 'color 0.2s', display: 'flex', alignItems: 'center' }}
              >
                运行结果 {result !== null && <span style={{ marginLeft: '6px', background: 'var(--success-color)', color: 'white', padding: '2px 6px', borderRadius: '10px', fontSize: '10px', lineHeight: 1 }}>!</span>}
              </button>
            </div>

            <div style={{ flex: 1, overflowY: 'auto', display: activeRightTab === 'config' ? 'flex' : 'none', flexDirection: 'column', gap: '20px' }}>
              <div style={{ display: 'flex', flexDirection: 'column' }}>
                <label style={{ fontSize: '13px', color: 'var(--text-muted)', marginBottom: '8px', fontWeight: '500' }}>选择数据模板 (resp)</label>
                <select 
                  style={{ width: '100%', padding: '8px 12px', background: 'var(--bg-color)', border: '1px solid var(--border-color)', borderRadius: '6px', color: 'var(--text-main)', fontSize: '13px', outline: 'none' }}
                  value={templateId} 
                  onChange={e => setTemplateId(e.target.value)}
                >
                  <option value="">-- 不使用模板 --</option>
                  {templates.map(t => <option key={t.id} value={t.id}>{t.name}</option>)}
                </select>
                {selectedTemplate && (
                  <pre style={{ marginTop: '12px', padding: '12px', background: 'var(--bg-color)', fontSize: '12px', borderRadius: '6px', border: '1px solid var(--border-color)', maxHeight: '120px', overflowY: 'auto', color: 'var(--text-main)', fontFamily: 'monospace' }}>
                    {selectedTemplate.data}
                  </pre>
                )}
              </div>

              <div style={{ display: 'flex', flexDirection: 'column' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '8px' }}>
                  <label style={{ margin: 0, fontSize: '13px', color: 'var(--text-muted)', fontWeight: '500' }}>调试请求参数 (req)</label>
                  <button 
                    onClick={() => formatJson(reqData, setReqData)}
                    style={{ fontSize: '11px', padding: '4px 10px', background: 'rgba(255,255,255,0.05)', border: '1px solid var(--border-color)', borderRadius: '4px', cursor: 'pointer', color: 'var(--text-main)', transition: 'background 0.2s' }}
                    onMouseOver={e => e.currentTarget.style.background = 'rgba(255,255,255,0.1)'} onMouseOut={e => e.currentTarget.style.background = 'rgba(255,255,255,0.05)'}
                  >
                    格式化 JSON
                  </button>
                </div>
                <div style={{ border: '1px solid var(--border-color)', borderRadius: '8px', overflow: 'hidden' }}>
                  <Editor height="150px" defaultLanguage="json" theme="vs-dark" value={reqData} onChange={v => setReqData(v || '')} options={{ minimap: { enabled: false }, lineNumbers: 'off', fontSize: 13, padding: { top: 8 } }} />
                </div>
              </div>

              <div style={{ display: 'flex', flexDirection: 'column' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '8px' }}>
                  <label style={{ margin: 0, fontSize: '13px', color: 'var(--text-muted)', fontWeight: '500' }}>Extra 信息 (extra)</label>
                  <button 
                    onClick={() => formatJson(extraData, setExtraData)}
                    style={{ fontSize: '11px', padding: '4px 10px', background: 'rgba(255,255,255,0.05)', border: '1px solid var(--border-color)', borderRadius: '4px', cursor: 'pointer', color: 'var(--text-main)', transition: 'background 0.2s' }}
                    onMouseOver={e => e.currentTarget.style.background = 'rgba(255,255,255,0.1)'} onMouseOut={e => e.currentTarget.style.background = 'rgba(255,255,255,0.05)'}
                  >
                    格式化 JSON
                  </button>
                </div>
                <div style={{ border: '1px solid var(--border-color)', borderRadius: '8px', overflow: 'hidden' }}>
                  <Editor height="150px" defaultLanguage="json" theme="vs-dark" value={extraData} onChange={v => setExtraData(v || '')} options={{ minimap: { enabled: false }, lineNumbers: 'off', fontSize: 13, padding: { top: 8 } }} />
                </div>
              </div>
            </div>

            <div style={{ flex: 1, overflowY: 'auto', display: activeRightTab === 'result' ? 'flex' : 'none', flexDirection: 'column', gap: '16px' }}>
              {loading && (
                <div style={{ flex: 1, display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', color: 'var(--text-muted)', gap: '16px' }}>
                  <div style={{ width: '36px', height: '36px', border: '3px solid var(--border-color)', borderTop: '3px solid var(--primary-color)', borderRadius: '50%', animation: 'spin 1s linear infinite' }} />
                  <span style={{ fontSize: '14px' }}>正在云端执行沙箱环境...</span>
                </div>
              )}

              {error && (
                <div style={{ padding: '16px', background: 'rgba(239, 68, 68, 0.1)', border: '1px solid rgba(239, 68, 68, 0.2)', color: 'var(--error-color)', borderRadius: '8px', display: 'flex', alignItems: 'flex-start', gap: '12px', fontSize: '14px', lineHeight: 1.5 }}>
                  <AlertCircle size={20} style={{ flexShrink: 0, marginTop: '2px' }} /> 
                  <div style={{ wordBreak: 'break-all' }}>{error}</div>
                </div>
              )}

              {result !== null && result !== undefined && (
                <div style={{ flex: 1, display: 'flex', flexDirection: 'column', border: '1px solid var(--border-color)', borderRadius: '8px', overflow: 'hidden', background: 'var(--bg-color)' }}>
                  <div style={{ padding: '10px 16px', backgroundColor: 'rgba(255,255,255,0.02)', color: 'var(--success-color)', fontSize: '13px', fontWeight: '500', display: 'flex', alignItems: 'center', gap: '8px', borderBottom: '1px solid var(--border-color)' }}>
                    <CheckCircle2 size={16} /> 执行成功
                  </div>
                  <div style={{ flex: 1, minHeight: '300px' }}>
                     <Editor
                       height="100%"
                       language={displayResult.language}
                       theme="vs-dark"
                       value={displayResult.value}
                       options={{
                         readOnly: true,
                         minimap: { enabled: false },
                         scrollBeyondLastLine: false,
                         fontSize: 13,
                         lineNumbers: 'on',
                         wordWrap: 'on',
                         padding: { top: 12 }
                       }}
                     />
                   </div>
                </div>
              )}

              {!loading && !error && result === null && (
                <div style={{ flex: 1, display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', color: 'var(--text-muted)', gap: '12px' }}>
                  <Play size={32} style={{ opacity: 0.3 }} />
                  <span style={{ fontSize: '14px' }}>点击下方“运行调试”按钮开始执行</span>
                </div>
              )}
            </div>
          </div>
        </div>

        <div style={{ borderTop: '1px solid var(--border-color)', padding: '16px 24px', display: 'flex', justifyContent: 'flex-end', gap: '12px', backgroundColor: 'rgba(255,255,255,0.02)', borderBottomLeftRadius: '12px', borderBottomRightRadius: '12px' }}>
          <button 
            onClick={onClose}
            style={{ padding: '8px 20px', borderRadius: '6px', border: '1px solid var(--border-color)', background: 'transparent', color: 'var(--text-main)', fontSize: '14px', fontWeight: '500', cursor: 'pointer', transition: 'all 0.2s' }}
            onMouseOver={e => { e.currentTarget.style.background = 'rgba(255,255,255,0.05)'; }} 
            onMouseOut={e => { e.currentTarget.style.background = 'transparent'; }}
          >
            取消
          </button>
          <button 
            onClick={handleRun} 
            disabled={loading}
            style={{ padding: '8px 24px', borderRadius: '6px', border: 'none', background: loading ? 'rgba(59,130,246,0.5)' : 'var(--primary-color)', color: 'white', fontSize: '14px', fontWeight: '500', cursor: loading ? 'not-allowed' : 'pointer', display: 'flex', alignItems: 'center', gap: '8px', transition: 'opacity 0.2s', opacity: loading ? 0.7 : 1, boxShadow: '0 2px 8px rgba(37, 99, 235, 0.3)' }}
            onMouseOver={e => !loading && (e.currentTarget.style.opacity = '0.9')} 
            onMouseOut={e => !loading && (e.currentTarget.style.opacity = '1')}
          >
            {loading ? '运行中...' : <><Play size={16} fill="currentColor" /> 运行调试</>}
          </button>
        </div>
      </div>
    </div>
  );
};

const CreateTemplateModal = ({ interfaceId, onClose, onSuccess }: { interfaceId: string, onClose: () => void, onSuccess: () => void }) => {
  const [name, setName] = useState('');
  const [data, setData] = useState('{\n  "id": 1,\n  "name": "template"\n}');

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await templateApi.create(interfaceId, { 
        template: { name, data, interface_id: interfaceId },
        user: 'admin'
      });
      onSuccess();
      onClose();
    } catch (err) {
      alert('创建失败');
    }
  };

  return (
    <Modal title="添加数据模板" onClose={onClose}>
      <form onSubmit={handleSubmit}>
        <div className="form-group">
          <label className="form-label">模板名称</label>
          <input className="form-input" value={name} onChange={e => setName(e.target.value)} placeholder="例如: 用户基础模板" required />
        </div>
        <div className="form-group">
          <label className="form-label">数据内容 (JSON)</label>
          <textarea className="form-input" style={{ height: '150px', fontFamily: 'monospace' }} value={data} onChange={e => setData(e.target.value)} required />
        </div>
        <div className="modal-footer">
          <button type="button" className="btn btn-secondary" onClick={onClose}>取消</button>
          <button type="submit" className="btn btn-primary">创建</button>
        </div>
      </form>
    </Modal>
  );
};

// --- Tree Components ---

const TreeItem = ({ module, onSelectInterface, selectedInterfaceId }: any) => {
  const [isOpen, setIsOpen] = useState(false);
  const [interfaces, setInterfaces] = useState<InterfaceInfo[]>([]);
  const [showCreateInterface, setShowCreateInterface] = useState(false);

  const fetchInterfaces = () => {
    interfaceApi.list(module.id).then((res: any) => {
      setInterfaces(res.data.interfaces || []);
    });
  };

  useEffect(() => {
    if (isOpen) {
      fetchInterfaces();
    }
  }, [isOpen, module.id]);

  return (
    <div className="tree-item-container">
      <div className="tree-node module-node" onClick={() => setIsOpen(!isOpen)}>
        <div className="node-content" style={{ flex: 1, minWidth: 0 }}>
          {isOpen ? <ChevronDown size={16} /> : <ChevronRight size={16} />}
          <Server size={16} className="node-icon" />
          <div style={{ display: 'flex', flexDirection: 'column', minWidth: 0, overflow: 'hidden' }}>
            <span className="node-label" style={{ fontWeight: '600', whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>{module.name}</span>
            <span style={{ fontSize: '10px', color: 'var(--text-muted)', whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>{module.service_name}</span>
          </div>
        </div>
        <button className="add-btn" onClick={(e) => { e.stopPropagation(); setShowCreateInterface(true); }}>
          <Plus size={14} />
        </button>
      </div>

      {isOpen && (
        <div className="tree-children">
          {interfaces.map((item) => (
            <div
              key={item.id}
              className={`tree-node interface-node ${selectedInterfaceId === item.id ? 'active' : ''}`}
              onClick={() => onSelectInterface(item)}
            >
              <div className="node-content">
                <span className={`method-tag ${item.method.toLowerCase()}`}>{item.method}</span>
                <span className="node-label">{item.name || item.url}</span>
              </div>
            </div>
          ))}
          {interfaces.length === 0 && (
            <div className="empty-node">暂无接口</div>
          )}
        </div>
      )}

      {showCreateInterface && (
        <CreateInterfaceModal
          moduleId={module.id}
          onClose={() => setShowCreateInterface(false)}
          onSuccess={fetchInterfaces}
        />
      )}
    </div>
  );
};

const InterfaceDetails = ({ interfaceInfo, moduleInfo }: { interfaceInfo: InterfaceInfo, moduleInfo?: ModuleInfo }) => {
  const [rules, setRules] = useState<MockRule[]>([]);
  const [templates, setTemplates] = useState<DataTemplate[]>([]);
  const [loading, setLoading] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [expandedTemplates, setExpandedTemplates] = useState<Record<string, boolean>>({});
  const [showCreateRule, setShowCreateRule] = useState(false);
  const [editingRule, setEditingRule] = useState<MockRule | undefined>(undefined);
  const [showCreateTemplate, setShowCreateTemplate] = useState(false);
  const [showDebugModal, setShowDebugModal] = useState(false);
  const [debugConfig, setDebugConfig] = useState<{script: string, templateId?: string}>({script: ''});
  const [activeTab, setActiveTab] = useState<'rules' | 'templates'>('rules');

  const handleOpenDebug = (script: string, templateId?: string) => {
    setDebugConfig({ script, templateId });
    setShowDebugModal(true);
  };

  const safeParseJSON = (str: string) => {
    try {
      return JSON.stringify(JSON.parse(str || '{}'), null, 2);
    } catch (e) {
      return str || '{}';
    }
  };

  const fetchData = async (silent = false) => {
    if (silent) {
      setRefreshing(true);
    } else {
      setLoading(true);
    }

    console.log(`[fetchData] Start fetching rules and templates for interface: ${interfaceInfo.id}`);
    
    // 设置一个超时保护，防止 Promise.all 永久挂起
    const timeoutPromise = new Promise((_, reject) => 
      setTimeout(() => reject(new Error("Request timeout after 10s")), 10000)
    );

    try {
      const [rulesRes, templatesRes]: any = await Promise.race([
        Promise.all([
          ruleApi.list(interfaceInfo.id),
          templateApi.list(interfaceInfo.id)
        ]),
        timeoutPromise
      ]);
      
      console.log(`[fetchData] Success: rules count=${rulesRes.data?.rules?.length || 0}, templates count=${templatesRes.data?.templates?.length || 0}`);
      
      if (rulesRes.data && rulesRes.data.code === 0) {
        setRules(rulesRes.data.rules || []);
      }
      if (templatesRes.data && templatesRes.data.code === 0) {
        setTemplates(templatesRes.data.templates || []);
      }
    } catch (err: any) {
      console.error("[fetchData] Error:", err);
      // 如果不是 silent 模式，可以在这里给用户提示
      if (!silent) {
        // setError("加载数据失败，请检查网络或刷新重试");
      }
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  };

  useEffect(() => {
    if (interfaceInfo && interfaceInfo.id) {
      fetchData();
    }
  }, [interfaceInfo.id]);

  const handleToggleStatus = async (rule: MockRule) => {
    try {
      const newStatus = rule.req_rule.status === 0 ? 1 : 0;
      const payload = {
        req_rule: { 
          ...rule.req_rule, 
          id: Number(rule.req_rule.id),
          interface_id: Number(interfaceInfo.id),
          template_id: Number(rule.req_rule.template_id || 0),
          status: newStatus 
        },
        resp_rule: { 
          ...rule.resp_rule, 
          id: Number(rule.resp_rule.id),
          interface_id: Number(interfaceInfo.id),
          status: newStatus 
        },
        user: 'admin'
      };
      await ruleApi.update(interfaceInfo.id, payload);
      fetchData(true);
    } catch (err) {
      alert('状态切换失败');
    }
  };

  const handleDelete = async (rule: MockRule) => {
    if (!window.confirm(`确定要删除规则 "${rule.req_rule.name}" 吗？`)) return;
    try {
      const res: any = await ruleApi.delete(interfaceInfo.id, rule.req_rule.id);
      if (res.data && res.data.code !== 0) {
        // 如果删除接口失败，尝试使用 update 接口软删除
        console.warn("Delete API failed, trying fallback update API:", res.data.message);
        const payload = {
          req_rule: { 
            ...rule.req_rule, 
            id: Number(rule.req_rule.id),
            interface_id: Number(interfaceInfo.id),
            template_id: Number(rule.req_rule.template_id || 0),
            status: 2 
          },
          resp_rule: { 
            ...rule.resp_rule, 
            id: Number(rule.resp_rule.id),
            interface_id: Number(interfaceInfo.id),
            status: 2 
          },
          user: 'admin'
        };
        const updateRes: any = await ruleApi.update(interfaceInfo.id, payload);
        if (updateRes.data && updateRes.data.code !== 0) {
          alert(`删除失败: ${updateRes.data.message || '未知错误'}`);
        } else {
          fetchData(true);
        }
      } else {
        fetchData(true);
      }
    } catch (err: any) {
      console.error("Delete rule failed:", err);
      const msg = err.response?.data?.message || err.message || '网络错误';
      alert(`删除失败: ${msg}`);
    }
  };

  const handleEdit = (rule: MockRule) => {
    setEditingRule(rule);
    setShowCreateRule(true);
  };

  const visibleRules = rules.filter(r => r.req_rule.status !== 2 && r.resp_rule.status !== 2);
  const visibleTemplates = templates.filter(t => t.status !== 2);

  const handleDeleteTemplate = async (tpl: DataTemplate) => {
    if (!window.confirm(`确定要删除模板 "${tpl.name}" 吗？`)) return;
    try {
      const res: any = await templateApi.delete(interfaceInfo.id, String(tpl.id));
      if (res.data && res.data.code === 0) {
        fetchData(true);
      } else {
        alert(`删除失败: ${res.data.message || '未知错误'}`);
      }
    } catch (err) {
      alert('删除失败，请稍后重试');
    }
  };

  if (loading) return (
    <div className="empty-state">
      <div className="loading-spinner" style={{ marginBottom: '12px' }}></div>
      <div>正在加载接口详情 (ID: {interfaceInfo.id})...</div>
      <button className="btn btn-secondary" style={{ marginTop: '20px' }} onClick={() => fetchData()}>
        强制重试
      </button>
    </div>
  );

  return (
    <div className="details-container" style={{ position: 'relative' }}>
      {refreshing && (
        <div style={{
          position: 'absolute',
          top: '0',
          right: '0',
          padding: '4px 12px',
          background: 'var(--card-bg)',
          borderLeft: '1px solid var(--border-color)',
          borderBottom: '1px solid var(--border-color)',
          borderRadius: '0 0 0 8px',
          fontSize: '12px',
          color: 'var(--text-muted)',
          zIndex: 10,
          display: 'flex',
          alignItems: 'center',
          gap: '6px',
          boxShadow: 'var(--shadow)'
        }}>
          <div className="loading-spinner" style={{ width: '12px', height: '12px', borderWidth: '2px' }}></div>
          刷新中...
        </div>
      )}
      <div className="header" style={{ marginBottom: '20px', display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
        <div>
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px', marginBottom: '8px' }}>
            <Server size={14} color="var(--text-muted)" />
            <span style={{ fontSize: '13px', color: 'var(--text-muted)', fontWeight: '500' }}>
              {moduleInfo?.name} 
              {moduleInfo?.service_name && <span style={{ marginLeft: '6px', fontSize: '12px', opacity: 0.7 }}>({moduleInfo.service_name})</span>}
            </span>
          </div>
          <h2 style={{ fontSize: '24px', fontWeight: 'bold', color: 'var(--text-main)', marginBottom: '12px' }}>{interfaceInfo.name || '未命名接口'}</h2>
          <div style={{ display: 'flex', alignItems: 'center', gap: '16px', flexWrap: 'wrap' }}>
            <p style={{ color: 'var(--text-muted)', fontSize: '14px', margin: 0, fontWeight: '500' }}>{interfaceInfo.method} {interfaceInfo.url}</p>
            <div style={{ display: 'flex', alignItems: 'center', gap: '8px', background: 'rgba(255, 255, 255, 0.05)', padding: '6px 12px', borderRadius: '6px', border: '1px solid var(--border-color)' }}>
              <span style={{ fontSize: '12px', color: 'var(--text-muted)' }}>Mock URL</span>
              <button 
                onClick={() => {
                  navigator.clipboard.writeText(`http://localhost:8889/${interfaceInfo.module_id}/${interfaceInfo.id}${interfaceInfo.url.startsWith('/') ? interfaceInfo.url : '/' + interfaceInfo.url}`);
                  alert('Mock URL 已复制');
                }}
                title="复制"
                style={{ background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-muted)', padding: '2px', display: 'flex', alignItems: 'center', transition: 'color 0.2s' }}
                onMouseOver={e => e.currentTarget.style.color = 'var(--text-main)'}
                onMouseOut={e => e.currentTarget.style.color = 'var(--text-muted)'}
              >
                <Copy size={14} />
              </button>
            </div>
          </div>
        </div>
      </div>

      <div className="card">
        <div className="tabs-header">
          <button 
            className={`tab-btn ${activeTab === 'rules' ? 'active' : ''}`}
            onClick={() => setActiveTab('rules')}
          >
            <Settings size={16} /> Mock 规则 ({visibleRules.length})
          </button>
          <button 
            className={`tab-btn ${activeTab === 'templates' ? 'active' : ''}`}
            onClick={() => setActiveTab('templates')}
          >
            <FileJson size={16} /> 数据模板 ({visibleTemplates.length})
          </button>
        </div>

        <div>
          {activeTab === 'rules' && (
            <div>
              <div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: '16px' }}>
                <button className="btn btn-primary" onClick={() => { setEditingRule(undefined); setShowCreateRule(true); }}>
                  <Plus size={14} style={{ marginRight: '4px' }} /> 添加规则
                </button>
              </div>
              {visibleRules.length > 0 ? (
                visibleRules.map((rule, idx) => (
                    <div key={idx} style={{ marginBottom: '32px', border: '1px solid var(--border-color)', borderRadius: '12px', overflow: 'hidden', opacity: rule.req_rule.status === 1 ? 0.6 : 1 }}>
                      <div style={{ background: 'var(--card-bg)', padding: '12px 20px', borderBottom: '1px solid var(--border-color)', display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                        <div style={{ display: 'flex', alignItems: 'center', gap: '12px' }}>
                          <div style={{ fontWeight: '600', fontSize: '15px', color: 'var(--text-main)' }}>{rule.req_rule.name}</div>
                          <span style={{ fontSize: '11px', color: 'var(--text-muted)', background: 'rgba(255, 255, 255, 0.05)', padding: '2px 6px', borderRadius: '4px' }}>Req ID: {rule.req_rule.id}</span>
                          <span style={{ fontSize: '11px', color: 'var(--text-muted)', background: 'rgba(255, 255, 255, 0.05)', padding: '2px 6px', borderRadius: '4px' }}>Resp ID: {rule.resp_rule.id}</span>
                        </div>
                        <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                          {/* 规则维度的 Mock URL */}
                          <div style={{ display: 'flex', alignItems: 'center', gap: '6px', background: 'rgba(255, 255, 255, 0.05)', padding: '4px 10px', borderRadius: '4px', border: '1px solid var(--border-color)' }}>
                            <span style={{ fontSize: '11px', color: 'var(--text-muted)' }}>Mock URL</span>
                            <button 
                              onClick={() => {
                                navigator.clipboard.writeText(`http://localhost:8889/${interfaceInfo.module_id}/${interfaceInfo.id}/${rule.req_rule.id}${interfaceInfo.url.startsWith('/') ? interfaceInfo.url : '/' + interfaceInfo.url}`);
                                alert('Mock 规则 URL 已复制');
                              }}
                              title="复制规则 Mock URL"
                              style={{ background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-muted)', padding: '2px', display: 'flex', alignItems: 'center', transition: 'color 0.2s' }}
                              onMouseOver={e => e.currentTarget.style.color = 'var(--text-main)'}
                              onMouseOut={e => e.currentTarget.style.color = 'var(--text-muted)'}
                            >
                              <Copy size={12} />
                            </button>
                          </div>

                          <div style={{ width: '1px', height: '16px', background: 'var(--border-color)', margin: '0 4px' }}></div>

                          <div className={`badge ${rule.req_rule.status === 0 ? 'badge-success' : 'badge-danger'}`}>
                            {rule.req_rule.status === 0 ? '已启用' : '已禁用'}
                          </div>
                          
                          <div style={{ width: '1px', height: '16px', background: 'var(--border-color)', margin: '0 4px' }}></div>
                          <button className="add-btn" title={rule.req_rule.status === 0 ? "禁用" : "启用"} onClick={() => handleToggleStatus(rule)}>
                            <Power size={14} color={rule.req_rule.status === 0 ? "var(--error-color)" : "var(--success-color)"} />
                          </button>
                          <button className="add-btn" title="编辑" onClick={() => handleEdit(rule)}>
                            <Edit size={14} color="var(--primary-color)" />
                          </button>
                          <button className="add-btn" title="删除" onClick={() => handleDelete(rule)}>
                            <Trash2 size={14} color="var(--error-color)" />
                          </button>
                        </div>
                      </div>
                      
                      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '1px', background: 'var(--border-color)' }}>
                        <div style={{ background: 'var(--bg-color)', padding: '20px' }}>
                          <h5 style={{ fontSize: '13px', fontWeight: '600', color: 'var(--text-muted)', marginBottom: '16px', textTransform: 'uppercase', display: 'flex', alignItems: 'center', gap: '6px' }}>
                            <Settings size={14} /> 流量请求特征 (Req Rule)
                          </h5>
                          <div style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
                            {(() => {
                              let details: any = { trace: {}, caller: {}, headers: [], body: [] };
                              try {
                                details = JSON.parse(rule.req_rule.rule_details || '{}');
                              } catch (e) {
                                console.error("Parse rule_details failed:", e);
                              }
                              return (
                                <>
                                  {(details.trace?.json_path || details.trace?.match_value) && (
                                    <div style={{ fontSize: '13px' }}>
                                      <div style={{ color: 'var(--text-muted)', marginBottom: '4px' }}>Trace 匹配</div>
                                      <code style={{ background: 'rgba(255, 255, 255, 0.05)', padding: '2px 6px', borderRadius: '4px' }}>{details.trace.json_path}</code>
                                      <span style={{ margin: '0 8px', color: 'var(--text-muted)' }}>→</span>
                                      <span style={{ fontWeight: '500' }}>{details.trace.match_value}</span>
                                    </div>
                                  )}
                                  {(details.caller?.json_path || details.caller?.match_value) && (
                                    <div style={{ fontSize: '13px' }}>
                                      <div style={{ color: 'var(--text-muted)', marginBottom: '4px' }}>Caller 匹配</div>
                                      <code style={{ background: 'rgba(255, 255, 255, 0.05)', padding: '2px 6px', borderRadius: '4px' }}>{details.caller.json_path}</code>
                                      <span style={{ margin: '0 8px', color: 'var(--text-muted)' }}>→</span>
                                      <span style={{ fontWeight: '500' }}>{details.caller.match_value}</span>
                                    </div>
                                  )}
                                  {details.headers?.length > 0 && (
                                    <div style={{ fontSize: '13px' }}>
                                      <div style={{ color: 'var(--text-muted)', marginBottom: '4px' }}>Headers 规则 ({details.headers.length})</div>
                                      {details.headers.map((h: any, i: number) => (
                                        <div key={i} style={{ marginBottom: '4px' }}>
                                          <code style={{ background: 'rgba(255, 255, 255, 0.05)', padding: '2px 6px', borderRadius: '4px' }}>{h.jsonPath}</code>
                                          <span style={{ margin: '0 6px', color: 'var(--primary-color)', fontWeight: 'bold' }}>{h.comparison}</span>
                                          <span>{h.value}</span>
                                        </div>
                                      ))}
                                    </div>
                                  )}
                                  {details.body?.length > 0 && (
                                    <div style={{ fontSize: '13px' }}>
                                      <div style={{ color: 'var(--text-muted)', marginBottom: '4px' }}>Body 规则 ({details.body.length})</div>
                                      {details.body.map((b: any, i: number) => (
                                        <div key={i} style={{ marginBottom: '4px' }}>
                                          <code style={{ background: 'rgba(255, 255, 255, 0.05)', padding: '2px 6px', borderRadius: '4px' }}>{b.jsonPath}</code>
                                          <span style={{ margin: '0 6px', color: 'var(--primary-color)', fontWeight: 'bold' }}>{b.comparison}</span>
                                          <span>{b.value}</span>
                                        </div>
                                      ))}
                                    </div>
                                  )}
                                  {!details.trace?.json_path && !details.caller?.json_path && !details.headers?.length && !details.body?.length && (
                                    <div style={{ color: 'var(--text-muted)', fontStyle: 'italic', fontSize: '13px' }}>无特定匹配规则</div>
                                  )}
                                </>
                              );
                            })()}
                          </div>
                        </div>
                        
                        <div style={{ background: 'var(--bg-color)', padding: '20px' }}>
                          <h5 style={{ fontSize: '13px', fontWeight: '600', color: 'var(--text-muted)', marginBottom: '16px', textTransform: 'uppercase', display: 'flex', alignItems: 'center', gap: '6px' }}>
                            <FileJson size={14} /> 响应规则 (Resp Rule)
                          </h5>
                          <div style={{ display: 'flex', flexDirection: 'column', gap: '12px' }}>
                            <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                              <span className="badge" style={{ background: rule.resp_rule.status_code < 400 ? 'rgba(16, 185, 129, 0.15)' : 'rgba(239, 68, 68, 0.15)', color: rule.resp_rule.status_code < 400 ? 'var(--success-color)' : 'var(--error-color)' }}>
                                HTTP {rule.resp_rule.status_code}
                              </span>
                              <span className="badge" style={{ background: 'rgba(255, 255, 255, 0.05)', color: 'var(--text-muted)' }}>
                                {rule.resp_rule.delay}ms 延时
                              </span>
                              <span className="badge" style={{ background: rule.resp_rule.type === 1 ? 'rgba(245, 158, 11, 0.15)' : 'rgba(59, 130, 246, 0.15)', color: rule.resp_rule.type === 1 ? 'var(--warning-color)' : 'var(--primary-color)' }}>
                                {rule.resp_rule.type === 1 ? 'Python 脚本' : 'JSON'}
                              </span>
                              {rule.resp_rule.type === 1 && (
                                <button 
                                  className="btn" 
                                  style={{ 
                                    padding: '2px 8px', 
                                    fontSize: '11px', 
                                    display: 'flex', 
                                    alignItems: 'center', 
                                    gap: '4px',
                                    background: 'var(--primary-color)',
                                    color: 'white',
                                    border: 'none',
                                    borderRadius: '4px'
                                  }}
                                  onClick={() => handleOpenDebug(rule.resp_rule.resp, rule.req_rule.template_id)}
                                >
                                  <Bug size={12} /> 调试脚本
                                </button>
                              )}
                            </div>

                            {rule.resp_rule.type === 1 && rule.req_rule.template_id && rule.req_rule.template_id !== "0" && (
                              <div style={{ display: 'flex', flexDirection: 'column', gap: '8px' }}>
                                <div 
                                  style={{ 
                                    fontSize: '12px', 
                                    color: 'var(--success-color)', 
                                    display: 'flex', 
                                    alignItems: 'center', 
                                    gap: '4px', 
                                    cursor: 'pointer',
                                    background: 'rgba(16, 185, 129, 0.1)',
                                    padding: '4px 8px',
                                    borderRadius: '4px',
                                    width: 'fit-content',
                                    userSelect: 'none'
                                  }}
                                  onClick={() => {
                                    const id = String(rule.req_rule.id);
                                    setExpandedTemplates(prev => ({ ...prev, [id]: !prev[id] }));
                                  }}
                                >
                                  <FileJson size={12} /> 
                                  <span>关联模板 ID: <strong>{rule.req_rule.template_id}</strong></span>
                                  {expandedTemplates[String(rule.req_rule.id)] ? <ChevronDown size={12} /> : <ChevronRight size={12} />}
                                </div>
                                
                                {expandedTemplates[String(rule.req_rule.id)] && (
                                  <div style={{ 
                                    border: '1px solid rgba(16, 185, 129, 0.2)', 
                                    borderRadius: '6px', 
                                    background: 'rgba(16, 185, 129, 0.05)', 
                                    padding: '8px',
                                    fontSize: '11px'
                                  }}>
                                    <div style={{ color: 'var(--success-color)', fontWeight: '500', marginBottom: '4px', display: 'flex', alignItems: 'center', gap: '4px' }}>
                                      模板内容 (对应脚本 resp 参数)
                                    </div>
                                    <pre style={{ 
                                      margin: 0, 
                                      padding: '8px', 
                                      background: 'var(--bg-color)', 
                                      borderRadius: '4px', 
                                      maxHeight: '120px', 
                                      overflowY: 'auto',
                                      border: '1px solid var(--border-color)',
                                      color: 'var(--text-main)',
                                      whiteSpace: 'pre-wrap',
                                      wordBreak: 'break-all'
                                    }}>
                                      {(() => {
                                        const tpl = templates.find(t => String(t.id) === String(rule.req_rule.template_id));
                                        return tpl ? tpl.data : '模板未找到或已删除';
                                      })()}
                                    </pre>
                                  </div>
                                )}
                              </div>
                            )}
 
                             <div style={{ border: '1px solid var(--border-color)', borderRadius: '8px', overflow: 'hidden', background: 'var(--bg-color)' }}>
                                <pre style={{
                                  margin: 0,
                                  padding: '16px',
                                  fontSize: '12px',
                                  color: 'var(--text-main)',
                                  fontFamily: "'Fira Code', 'JetBrains Mono', monospace",
                                  maxHeight: '240px',
                                  overflowY: 'auto',
                                  whiteSpace: 'pre-wrap',
                                  wordBreak: 'break-all',
                                  lineHeight: '1.6'
                                }}>
                                  {safeParseJSON(rule.resp_rule.resp)}
                                </pre>
                              </div>
                          </div>
                        </div>
                      </div>
                    </div>
                ))
              ) : (
                <div className="empty-state" style={{ padding: '40px' }}>
                  <p style={{ color: 'var(--text-muted)' }}>暂无 Mock 规则</p>
                </div>
              )}
            </div>
          )}

          {activeTab === 'templates' && (
            <div>
              <div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: '16px' }}>
                <button className="btn btn-primary" style={{ backgroundColor: 'var(--success-color)', borderColor: 'var(--success-color)', color: 'white' }} onClick={() => setShowCreateTemplate(true)}>
                  <Plus size={14} style={{ marginRight: '4px' }} /> 添加模板
                </button>
              </div>
              {visibleTemplates.length > 0 ? (
                visibleTemplates.map((tpl, idx) => (
                  <div key={idx} style={{ marginBottom: '24px', borderBottom: '1px solid var(--border-color)', paddingBottom: '24px' }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: '12px' }}>
                      <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                        <div style={{ fontWeight: '600', fontSize: '15px', color: 'var(--text-main)' }}>{tpl.name}</div>
                        <span style={{ fontSize: '11px', color: 'var(--text-muted)', background: 'rgba(255, 255, 255, 0.05)', padding: '2px 6px', borderRadius: '4px' }}>ID: {tpl.id}</span>
                      </div>
                      <button 
                        className="add-btn" 
                        title="删除模板" 
                        onClick={() => handleDeleteTemplate(tpl)}
                        style={{ color: 'var(--error-color)' }}
                      >
                        <Trash2 size={14} />
                      </button>
                    </div>
                    <div className="code-block">
                      {safeParseJSON(tpl.data)}
                    </div>
                  </div>
                ))
              ) : (
                <div className="empty-state" style={{ padding: '40px' }}>
                  <p style={{ color: 'var(--text-muted)' }}>暂无数据模板</p>
                </div>
              )}
            </div>
          )}
        </div>
      </div>

      {showCreateRule && (
        <CreateRuleModal
          interfaceId={interfaceInfo.id}
          initialData={editingRule}
          onClose={() => { setShowCreateRule(false); setEditingRule(undefined); }}
          onSuccess={fetchData}
        />
      )}

      {showCreateTemplate && (
        <CreateTemplateModal
          interfaceId={interfaceInfo.id}
          onClose={() => setShowCreateTemplate(false)}
          onSuccess={fetchData}
        />
      )}

      {showDebugModal && (
        <DebugModal
          templates={templates}
          initialConfig={debugConfig}
          onClose={() => setShowDebugModal(false)}
        />
      )}
    </div>
  );
};

function App() {
  const [modules, setModules] = useState<ModuleInfo[]>([]);
  const [selectedInterface, setSelectedInterface] = useState<InterfaceInfo | null>(null);
  const [activeView, setActiveView] = useState<'mock' | 'debug'>('mock');
  const [error, setError] = useState<string | null>(null);
  const [showCreateModule, setShowCreateModule] = useState(false);

  const fetchModules = () => {
    moduleApi.list().then((res: any) => {
      setModules(res.data.modules || []);
      setError(null);
    }).catch(err => {
      console.error("Failed to fetch modules:", err);
      setError("无法连接到后端服务，请检查后端是否已启动且 CORS 配置正确。");
    });
  };

  const handleSelectInterface = (interfaceInfo: InterfaceInfo) => {
    setSelectedInterface(interfaceInfo);
    setActiveView('mock');
  };

  useEffect(() => {
    fetchModules();
  }, []);

  if (error) {
    return (
      <div className="empty-state" style={{ height: '100vh' }}>
        <div style={{ color: 'var(--error-color)', marginBottom: '16px' }}>{error}</div>
        <button className="btn btn-primary" onClick={() => window.location.reload()}>重试</button>
      </div>
    );
  }

  return (
    <div className="app-container">
      <aside className="sidebar">
        <div className="sidebar-logo">
          <Server size={24} color="var(--primary-color)" />
          MockServer
        </div>

        <div style={{ padding: '0 8px 16px 8px', borderBottom: '1px solid var(--border-color)', marginBottom: '16px' }}>
          <button 
            className={`nav-item ${activeView === 'mock' ? 'active' : ''}`}
            onClick={() => setActiveView('mock')}
            style={{ width: '100%', display: 'flex', alignItems: 'center', gap: '8px', padding: '8px 12px', borderRadius: '6px', border: 'none', background: activeView === 'mock' ? 'rgba(59, 130, 246, 0.1)' : 'transparent', color: activeView === 'mock' ? 'var(--primary-color)' : 'var(--text-muted)', cursor: 'pointer', fontSize: '14px', fontWeight: activeView === 'mock' ? '600' : '400', marginBottom: '4px' }}
          >
            <Globe size={18} /> Mock 管理
          </button>
          <button 
            className={`nav-item ${activeView === 'debug' ? 'active' : ''}`}
            onClick={() => setActiveView('debug')}
            style={{ width: '100%', display: 'flex', alignItems: 'center', gap: '8px', padding: '8px 12px', borderRadius: '6px', border: 'none', background: activeView === 'debug' ? 'rgba(59, 130, 246, 0.1)' : 'transparent', color: activeView === 'debug' ? 'var(--primary-color)' : 'var(--text-muted)', cursor: 'pointer', fontSize: '14px', fontWeight: activeView === 'debug' ? '600' : '400' }}
          >
            <Bug size={18} /> 脚本调试
          </button>
        </div>
        
        <div style={{ flex: 1, overflowY: 'auto', paddingRight: '4px' }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '16px' }}>
            <div style={{ fontSize: '11px', fontWeight: '600', color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '0.05em' }}>
              模块与接口
            </div>
            <button className="add-btn" style={{ padding: '2px 6px' }} onClick={() => setShowCreateModule(true)}>
              <Plus size={14} />
            </button>
          </div>
          
          <div className="tree-container">
            {modules.length > 0 ? (
              modules.map((mod) => (
                <TreeItem
                  key={mod.id}
                  module={mod}
                  selectedInterfaceId={selectedInterface?.id}
                  onSelectInterface={handleSelectInterface}
                />
              ))
            ) : (
              <div style={{ padding: '20px', textAlign: 'center', color: 'var(--text-muted)', fontSize: '13px' }}>
                点击上方“新建模块”开始
              </div>
            )}
          </div>
        </div>
      </aside>

      <main className="main-content">
        {activeView === 'debug' ? (
          <RunpyDebug />
        ) : selectedInterface ? (
          <InterfaceDetails 
            interfaceInfo={selectedInterface} 
            moduleInfo={modules.find(m => String(m.id) === String(selectedInterface.module_id))} 
          />
        ) : (
          <div className="empty-state" style={{ height: '100%' }}>
            <div style={{ background: 'var(--card-bg)', padding: '20px', borderRadius: '50%', marginBottom: '20px' }}>
              <Globe size={48} color="var(--text-muted)" />
            </div>
            <h2 style={{ fontSize: '20px', fontWeight: '600', color: 'var(--text-main)' }}>欢迎使用 MockServer</h2>
            <p style={{ color: 'var(--text-muted)', marginTop: '8px' }}>请从左侧树形菜单选择一个接口查看详情，或点击左侧“脚本调试”开始调试。</p>
            <button className="btn btn-primary" style={{ marginTop: '24px' }} onClick={() => setShowCreateModule(true)}>
              立即创建模块
            </button>
          </div>
        )}
      </main>

      {showCreateModule && (
        <CreateModuleModal
          onClose={() => setShowCreateModule(false)}
          onSuccess={fetchModules}
        />
      )}
    </div>
  );
}

export default App;
