import React, { useState } from 'react';
import { Plus } from 'lucide-react';
import { ruleApi } from '../api';

const Rules = () => {
  const [showModal, setShowModal] = useState(false);
  const [formData, setFormData] = useState({
    interface_id: '',
    req_name: '',
    rule_details: '{"headers": {"X-Mock": "true"}}',
    resp_name: '',
    status_code: 200,
    delay: 0,
    resp_content: '{"msg": "success", "data": {}}',
  });

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await ruleApi.create(formData.interface_id, {
        req_rule: {
          interface_id: Number(formData.interface_id),
          name: formData.req_name,
          rule_details: formData.rule_details,
          status: 0,
        },
        resp_rule: {
          interface_id: Number(formData.interface_id),
          name: formData.resp_name,
          status_code: Number(formData.status_code),
          delay: Number(formData.delay),
          resp: formData.resp_content,
          status: 0,
        },
        user: 'admin',
      });
      alert('Mock 规则配置成功');
      setShowModal(false);
    } catch (error: any) {
      alert('配置失败: ' + error.message);
    }
  };

  return (
    <div>
      <div className="header">
        <h1>规则配置</h1>
        <button className="btn btn-primary" onClick={() => setShowModal(true)}>
          <Plus size={16} />
          配置 Mock 规则
        </button>
      </div>

      <div className="card">
        <table className="table">
          <thead>
            <tr>
              <th>规则名称</th>
              <th>接口ID</th>
              <th>状态码</th>
              <th>延时(ms)</th>
              <th>规则详情</th>
              <th>状态</th>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td>示例规则</td>
              <td>1</td>
              <td>200</td>
              <td>100</td>
              <td>headers.X-Mock == true</td>
              <td><span className="badge badge-success">生效中</span></td>
            </tr>
          </tbody>
        </table>
      </div>

      {showModal && (
        <div className="modal-overlay" style={{ alignItems: 'flex-start', paddingTop: '50px', overflowY: 'auto' }}>
          <div className="modal-content" style={{ maxWidth: '800px' }}>
            <h2>配置 Mock 规则</h2>
            <form onSubmit={handleSubmit} style={{ marginTop: '20px' }}>
              <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '20px' }}>
                {/* 请求规则部分 */}
                <div>
                  <h3 style={{ fontSize: '16px', marginBottom: '15px', color: 'var(--primary-color)' }}>1. 请求匹配规则 (Req Rule)</h3>
                  <div className="form-group">
                    <label className="form-label">所属接口ID</label>
                    <input
                      type="number"
                      className="form-input"
                      value={formData.interface_id}
                      onChange={(e) => setFormData({ ...formData, interface_id: e.target.value })}
                      required
                    />
                  </div>
                  <div className="form-group">
                    <label className="form-label">请求规则名称</label>
                    <input
                      type="text"
                      className="form-input"
                      value={formData.req_name}
                      onChange={(e) => setFormData({ ...formData, req_name: e.target.value })}
                      required
                    />
                  </div>
                  <div className="form-group">
                    <label className="form-label">特征匹配逻辑 (JSON)</label>
                    <textarea
                      className="form-input"
                      style={{ minHeight: '100px' }}
                      value={formData.rule_details}
                      onChange={(e) => setFormData({ ...formData, rule_details: e.target.value })}
                    />
                  </div>
                </div>

                {/* 响应规则部分 */}
                <div>
                  <h3 style={{ fontSize: '16px', marginBottom: '15px', color: 'var(--success-color)' }}>2. 响应规则 (Resp Rule)</h3>
                  <div className="form-group">
                    <label className="form-label">响应规则名称</label>
                    <input
                      type="text"
                      className="form-input"
                      value={formData.resp_name}
                      onChange={(e) => setFormData({ ...formData, resp_name: e.target.value })}
                      required
                    />
                  </div>
                  <div className="form-group">
                    <label className="form-label">HTTP 状态码</label>
                    <input
                      type="number"
                      className="form-input"
                      value={formData.status_code}
                      onChange={(e) => setFormData({ ...formData, status_code: Number(e.target.value) })}
                    />
                  </div>
                  <div className="form-group">
                    <label className="form-label">响应延时 (ms)</label>
                    <input
                      type="number"
                      className="form-input"
                      value={formData.delay}
                      onChange={(e) => setFormData({ ...formData, delay: Number(e.target.value) })}
                    />
                  </div>
                  <div className="form-group">
                    <label className="form-label">响应内容 (JSON)</label>
                    <textarea
                      className="form-input"
                      style={{ minHeight: '100px' }}
                      value={formData.resp_content}
                      onChange={(e) => setFormData({ ...formData, resp_content: e.target.value })}
                    />
                  </div>
                </div>
              </div>

              <div style={{ display: 'flex', gap: '10px', justifyContent: 'flex-end', marginTop: '30px' }}>
                <button type="button" className="btn" onClick={() => setShowModal(false)}>取消</button>
                <button type="submit" className="btn btn-primary">提交配置</button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};

export default Rules;
