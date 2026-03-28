import React, { useState } from 'react';
import { Plus } from 'lucide-react';
import { moduleApi } from '../api';

const Modules = () => {
  const [showModal, setShowModal] = useState(false);
  const [formData, setFormData] = useState({
    name: '',
    service_name: '',
    port: 80,
    protocol: 1, // 1: HTTP
  });

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await moduleApi.create({
        module: {
          ...formData,
          port: Number(formData.port),
        },
        user: 'admin',
      });
      alert('模块创建成功');
      setShowModal(false);
      // TODO: 重新加载列表 (目前后端还没有 List 接口)
    } catch (error: any) {
      alert('创建失败: ' + error.message);
    }
  };

  return (
    <div>
      <div className="header">
        <h1>模块管理</h1>
        <button className="btn btn-primary" onClick={() => setShowModal(true)}>
          <Plus size={16} />
          注册模块
        </button>
      </div>

      <div className="card">
        <table className="table">
          <thead>
            <tr>
              <th>模块名称</th>
              <th>服务名</th>
              <th>端口</th>
              <th>协议</th>
              <th>状态</th>
            </tr>
          </thead>
          <tbody>
            {/* 示例数据 */}
            <tr>
              <td>示例模块</td>
              <td>example.service</td>
              <td>8080</td>
              <td>HTTP</td>
              <td><span className="badge badge-success">运行中</span></td>
            </tr>
          </tbody>
        </table>
      </div>

      {showModal && (
        <div className="modal-overlay">
          <div className="modal-content">
            <h2>注册新模块</h2>
            <form onSubmit={handleSubmit} style={{ marginTop: '20px' }}>
              <div className="form-group">
                <label className="form-label">模块名称</label>
                <input
                  type="text"
                  className="form-input"
                  value={formData.name}
                  onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                  required
                />
              </div>
              <div className="form-group">
                <label className="form-label">服务名称 (Service Name)</label>
                <input
                  type="text"
                  className="form-input"
                  value={formData.service_name}
                  onChange={(e) => setFormData({ ...formData, service_name: e.target.value })}
                  required
                />
              </div>
              <div className="form-group">
                <label className="form-label">端口</label>
                <input
                  type="number"
                  className="form-input"
                  value={formData.port}
                  onChange={(e) => setFormData({ ...formData, port: Number(e.target.value) })}
                  required
                />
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

export default Modules;
