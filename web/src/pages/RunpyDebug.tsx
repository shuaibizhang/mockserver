import React, { useState } from 'react';
import api from '../api';
import Editor from '@monaco-editor/react';
import { 
  Play, 
  Search, 
  Code, 
  FileJson, 
  AlertCircle, 
  CheckCircle2, 
  ChevronDown, 
  ChevronRight,
  Zap,
  Copy,
  Terminal
} from 'lucide-react';

interface DebugResult {
  execution_id: string;
  new_execution_id: string;
  script: string;
  req_data: any;
  resp_template: any;
  result: any;
}

const RunpyDebug: React.FC = () => {
  const [executionId, setExecutionId] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [debugResult, setDebugResult] = useState<DebugResult | null>(null);

  // 折叠状态
  const [showOriginal, setShowOriginal] = useState(false);
  
  // 拼装脚本内容
  const [integratedScript, setIntegratedScript] = useState('');
  const [integratedReq, setIntegratedReq] = useState('');
  const [integratedResp, setIntegratedResp] = useState('');
  const [runResult, setRunResult] = useState<any>(null);
  const [runLoading, setRunLoading] = useState(false);

  const handleDebug = async () => {
    if (!executionId) return;
    setLoading(true);
    setError(null);
    setRunResult(null);
    try {
      const response = await api.get(`/debug/runpy?execution_id=${executionId}`);
      const data = response.data;
      if (data.code !== 0) {
        throw new Error(data.message || '调试失败');
      }
      
      let reqData = data.req_data;
      let respTemplate = data.resp_template;
      try { if (typeof reqData === 'string') reqData = JSON.parse(reqData); } catch (e) {}
      try { if (typeof respTemplate === 'string') respTemplate = JSON.parse(respTemplate); } catch (e) {}

      const debugRes: DebugResult = {
        execution_id: data.execution_id,
        new_execution_id: data.new_execution_id,
        script: data.script,
        req_data: reqData,
        resp_template: respTemplate,
        result: data.result,
      };
      
      setDebugResult(debugRes);
      
      // 自动拼装脚本
      const assembled = assembleScript(debugRes.script, debugRes.req_data, debugRes.resp_template);
      setIntegratedScript(assembled);
      setIntegratedReq(JSON.stringify(debugRes.req_data, null, 2));
      setIntegratedResp(JSON.stringify(debugRes.resp_template, null, 2));
      
      setShowOriginal(false); // 获取结果后默认折叠原始数据
    } catch (err: any) {
      setError(err.response?.data?.error || err.message || '调试失败');
    } finally {
      setLoading(false);
    }
  };

  const assembleScript = (script: string, req: any, resp: any) => {
    return `import json

# --- 用户脚本 (DoAction) ---
${script}

# --- 调试数据 ---
req_data = ${JSON.stringify(req, null, 4)}
resp_template = ${JSON.stringify(resp, null, 4)}

# --- 本地执行入口 ---
if __name__ == "__main__":
    # 在本地 Python 环境直接运行时，会执行以下代码
    try:
        result = DoAction(req_data, resp_template)
        print("执行成功，结果如下：")
        print(result)
    except Exception as e:
        print(f"执行失败: {e}")
`;
  };

  const handleRunIntegrated = async () => {
    setRunLoading(true);
    setError(null);
    try {
      let reqObj, respObj;
      try {
        reqObj = JSON.parse(integratedReq);
      } catch (e) {
        throw new Error('请求数据 JSON 格式错误');
      }
      try {
        respObj = JSON.parse(integratedResp);
      } catch (e) {
        throw new Error('响应模板 JSON 格式错误');
      }

      const response = await api.post('/debug/runpy', {
        script: integratedScript,
        req_data: JSON.stringify(reqObj),
        resp_template: JSON.stringify(respObj)
      });
      const data = response.data;
      if (data.code !== 0) {
        throw new Error(data.message || '运行失败');
      }
      
      let parsedResult = data.result;
      try {
        if (typeof data.result === 'string') {
          parsedResult = JSON.parse(data.result);
        }
      } catch (e) {}

      setRunResult(parsedResult);
    } catch (err: any) {
      setError(err.response?.data?.error || err.message || '运行失败');
    } finally {
      setRunLoading(false);
    }
  };

  const formatJSON = (data: any) => {
    try {
      if (typeof data === 'string') {
        try {
          return JSON.stringify(JSON.parse(data), null, 2);
        } catch (e) {
          return data;
        }
      }
      return JSON.stringify(data, null, 2);
    } catch (e) {
      return String(data);
    }
  };

  return (
    <div className="debug-container" style={{ padding: '24px', height: '100%', overflowY: 'auto', backgroundColor: 'var(--bg-color)' }}>
      <div style={{ marginBottom: '24px' }}>
        <h1 style={{ fontSize: '24px', fontWeight: 'bold', color: 'var(--text-main)', marginBottom: '8px' }}>Python 脚本调试</h1>
        <p style={{ color: 'var(--text-muted)' }}>根据 execution_id 获取历史请求数据和脚本，支持拼装脚本直接调试</p>
      </div>

      <div style={{ display: 'flex', gap: '12px', marginBottom: '24px', backgroundColor: 'var(--card-bg)', padding: '16px', borderRadius: '12px', border: '1px solid var(--border-color)' }}>
        <div style={{ flex: 1, position: 'relative' }}>
          <Search size={18} style={{ position: 'absolute', left: '12px', top: '50%', transform: 'translateY(-50%)', color: 'var(--text-muted)' }} />
          <input
            type="text"
            className="form-input"
            style={{ paddingLeft: '40px', margin: 0, border: '1px solid var(--border-color)' }}
            placeholder="输入 execution_id (例如: 1234567890)"
            value={executionId}
            onChange={(e) => setExecutionId(e.target.value)}
            onKeyDown={(e) => e.key === 'Enter' && handleDebug()}
          />
        </div>
        <button
          className="btn btn-primary"
          onClick={handleDebug}
          disabled={loading || !executionId}
          style={{ display: 'flex', alignItems: 'center', gap: '8px', minWidth: '120px', justifyContent: 'center' }}
        >
          {loading ? '查询中...' : <><Search size={18} /> 获取历史记录</>}
        </button>
      </div>

      {error && (
        <div style={{ backgroundColor: 'rgba(239, 68, 68, 0.1)', border: '1px solid rgba(239, 68, 68, 0.2)', color: 'var(--error-color)', padding: '12px', borderRadius: '8px', marginBottom: '24px', display: 'flex', alignItems: 'center', gap: '8px' }}>
          <AlertCircle size={18} />
          {error}
        </div>
      )}

      {debugResult && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: '20px' }}>
          
          {/* 原始数据折叠展示 */}
          <div style={{ backgroundColor: 'var(--card-bg)', borderRadius: '12px', border: '1px solid var(--border-color)', overflow: 'hidden' }}>
            <div 
              style={{ padding: '12px 16px', backgroundColor: 'var(--border-color)', display: 'flex', alignItems: 'center', justifyContent: 'space-between', cursor: 'pointer' }}
              onClick={() => setShowOriginal(!showOriginal)}
            >
              <div style={{ display: 'flex', alignItems: 'center', gap: '8px', fontWeight: '600', color: 'var(--text-main)' }}>
                <Terminal size={18} /> 历史原始数据 (ID: {debugResult.execution_id})
              </div>
              {showOriginal ? <ChevronDown size={20} /> : <ChevronRight size={20} />}
            </div>
            
            {showOriginal && (
              <div style={{ padding: '16px', display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '16px' }}>
                <div style={{ gridColumn: 'span 2' }}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: '8px', marginBottom: '8px', fontSize: '14px', fontWeight: '500', color: 'var(--text-main)' }}>
                    <Code size={16} /> 原始脚本
                  </div>
                  <div style={{ border: '1px solid var(--border-color)', borderRadius: '6px', overflow: 'hidden' }}>
                    <Editor height="200px" defaultLanguage="python" theme="vs-dark" value={debugResult.script} options={{ readOnly: true, minimap: { enabled: false } }} />
                  </div>
                </div>
                <div>
                  <div style={{ display: 'flex', alignItems: 'center', gap: '8px', marginBottom: '8px', fontSize: '14px', fontWeight: '500', color: 'var(--text-main)' }}>
                    <FileJson size={16} /> 请求数据
                  </div>
                  <div style={{ border: '1px solid var(--border-color)', borderRadius: '6px', overflow: 'hidden' }}>
                    <Editor height="150px" defaultLanguage="json" theme="vs-dark" value={formatJSON(debugResult.req_data)} options={{ readOnly: true, minimap: { enabled: false } }} />
                  </div>
                </div>
                <div>
                  <div style={{ display: 'flex', alignItems: 'center', gap: '8px', marginBottom: '8px', fontSize: '14px', fontWeight: '500', color: 'var(--text-main)' }}>
                    <FileJson size={16} /> 响应模板
                  </div>
                  <div style={{ border: '1px solid var(--border-color)', borderRadius: '6px', overflow: 'hidden' }}>
                    <Editor height="150px" defaultLanguage="json" theme="vs-dark" value={formatJSON(debugResult.resp_template)} options={{ readOnly: true, minimap: { enabled: false } }} />
                  </div>
                </div>
              </div>
            )}
          </div>

          {/* 拼装调试区域 */}
          <div style={{ backgroundColor: 'var(--card-bg)', borderRadius: '12px', border: '1px solid var(--border-color)', overflow: 'hidden', boxShadow: 'var(--shadow)' }}>
            <div style={{ padding: '12px 16px', backgroundColor: 'rgba(59, 130, 246, 0.1)', borderBottom: '1px solid var(--border-color)', display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: '8px', fontWeight: '600', color: 'var(--primary-color)' }}>
                <Zap size={18} /> 交互式拼装调试
              </div>
              <div style={{ display: 'flex', gap: '8px' }}>
                <button 
                  className="btn" 
                  style={{ padding: '4px 12px', fontSize: '13px', display: 'flex', alignItems: 'center', gap: '4px', backgroundColor: 'transparent', border: '1px solid var(--primary-color)', color: 'var(--primary-color)' }}
                  onClick={() => {
                    navigator.clipboard.writeText(integratedScript);
                    alert('脚本已复制到剪贴板');
                  }}
                >
                  <Copy size={14} /> 复制全量脚本
                </button>
                <button 
                  className="btn btn-primary" 
                  style={{ padding: '4px 16px', fontSize: '13px', display: 'flex', alignItems: 'center', gap: '6px', backgroundColor: 'var(--primary-color)' }}
                  onClick={handleRunIntegrated}
                  disabled={runLoading}
                >
                  {runLoading ? '运行中...' : <><Play size={14} /> 立即运行</>}
                </button>
              </div>
            </div>

            <div style={{ padding: '16px', display: 'flex', flexDirection: 'column', gap: '16px' }}>
              <div style={{ display: 'grid', gridTemplateColumns: '2fr 1fr', gap: '16px' }}>
                <div>
                  <div style={{ marginBottom: '8px', fontSize: '14px', fontWeight: '500', color: 'var(--text-muted)' }}>拼装脚本 (可编辑 DoAction 逻辑)</div>
                  <div style={{ border: '1px solid var(--border-color)', borderRadius: '8px', overflow: 'hidden' }}>
                    <Editor
                      height="450px"
                      defaultLanguage="python"
                      theme="vs-dark"
                      value={integratedScript}
                      onChange={(val) => setIntegratedScript(val || '')}
                      options={{ minimap: { enabled: false }, fontSize: 13 }}
                    />
                  </div>
                </div>
                <div style={{ display: 'flex', flexDirection: 'column', gap: '16px' }}>
                  <div>
                    <div style={{ marginBottom: '8px', fontSize: '14px', fontWeight: '500', color: 'var(--text-muted)' }}>调试请求参数 (JSON)</div>
                    <div style={{ border: '1px solid var(--border-color)', borderRadius: '8px', overflow: 'hidden' }}>
                      <Editor
                        height="205px"
                        defaultLanguage="json"
                        theme="vs-dark"
                        value={integratedReq}
                        onChange={(val) => setIntegratedReq(val || '')}
                        options={{ minimap: { enabled: false }, fontSize: 12, lineNumbers: 'off' }}
                      />
                    </div>
                  </div>
                  <div>
                    <div style={{ marginBottom: '8px', fontSize: '14px', fontWeight: '500', color: 'var(--text-muted)' }}>调试响应模板 (JSON)</div>
                    <div style={{ border: '1px solid var(--border-color)', borderRadius: '8px', overflow: 'hidden' }}>
                      <Editor
                        height="205px"
                        defaultLanguage="json"
                        theme="vs-dark"
                        value={integratedResp}
                        onChange={(val) => setIntegratedResp(val || '')}
                        options={{ minimap: { enabled: false }, fontSize: 12, lineNumbers: 'off' }}
                      />
                    </div>
                  </div>
                </div>
              </div>

              {/* 运行结果展示 */}
              {runResult && (
                <div style={{ marginTop: '8px', border: '1px solid rgba(16, 185, 129, 0.5)', borderRadius: '8px', overflow: 'hidden' }}>
                  <div style={{ padding: '8px 16px', backgroundColor: 'rgba(16, 185, 129, 0.1)', color: 'var(--success-color)', fontWeight: '600', fontSize: '14px', display: 'flex', alignItems: 'center', gap: '8px' }}>
                    <CheckCircle2 size={16} /> 运行结果
                  </div>
                  <div style={{ padding: '12px', backgroundColor: 'var(--bg-color)' }}>
                    <pre style={{ margin: 0, fontSize: '13px', whiteSpace: 'pre-wrap', color: 'var(--text-main)' }}>
                      {formatJSON(runResult)}
                    </pre>
                  </div>
                </div>
              )}
            </div>
          </div>

        </div>
      )}
    </div>
  );
};

export default RunpyDebug;

