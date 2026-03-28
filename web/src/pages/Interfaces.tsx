import React, { useState } from 'react';
import { Plus } from 'lucide-react';
import { interfaceApi } from '../api';

const Interfaces = () => {
  const [showModal, setShowModal] = useState(false);
  const [formData, setFormData] = useState({
    name: '',
    url: '',
    method: 'POST',
    module_id: '',
  });

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await interfaceApi.create(formData.module_id, {
        interface: {
          ...formData,
          module_id: Number(formData.module_id),
        },
        user: 'admin',
      });
      alert('接口注册成功');
      setShowModal(false);
    } catch (error: any) {
      alert('注册失败: ' + error.message);
    }
  };

  return (
    <div>
      <div className="header">
        <h1>接口管理</h1>
        <button className="btn btn-primary" onClick={() => setShowModal(true)}>
          <Plus size={16} />
          注册接口
        </button>
      </div>

      <div className="card">
        <table className="table">
          <thead>
            <tr>
              <th>接口名称</th>
              <th>路径 (URL)</th>
              <th>方法</th>
              <th>所属模块ID</th>
              <th>状态</th>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td>测试接口</td>
              <td>/v1/user/info</td>
              <td>GET</td>
              <td>1</td>
              <td><span className="badge badge-success">已注册</span></td>
            </tr>
          </tbody>
        </table>
      </div>

      {showModal && (
        <div className="modal-overlay">
          <div className="modal-content">
            <h2>注册新接口</h2>
            <form onSubmit={handleSubmit} style={{ marginTop: '20px' }}>
              <div className="form-group">
                <label className="form-label">所属模块ID</label>
                <input
                  type="number"
                  className="form-input"
                  value={formData.module_id}
                  onChange={(e) => setFormData({ ...formData, module_id: e.target.value })}
                  required
                />
              </div>
              <div className="form-group">
                <label className="form-label">接口描述名称</label>
                <input
                  type="text"
                  className="form-input"
                  value={formData.name}
                  onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                  required
                />
              </div>
              <div className="form-group">
                <label className="form-label">接口路径 (URL)</label>
                <input
                  type="text"
                  className="form-input"
                  placeholder="/v1/example"
                  value={formData.url}
                  onChange={(e) => setFormData({ ...formData, url: e.target.value })}
                  required
                />
              </div>
              <div className="form-group">
                <label className="form-label">请求方法</label>
                <select
                  className="form-input"
                  value={formData.method}
                  onChange={(e) => setFormData({ ...formData, method: e.target.value })}
                >
                  <option value="GET">GET</option>
                  <option value="POST">POST</option>
                  <option value="PUT">PUT</option>
                  <option value="DELETE">DELETE</option>
                </select>
              </div>
              <div style={{ display: 'flex', gap: '10px', justifyContent: 'flex-end', marginTop: '30px' }}>
                <button type="button" className="btn" onClick={() => setShowModal(false)}>取消</button>
                <button type="submit" className="btn btn-primary">提交</button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};

export default Interfaces;
