import { useEffect, useState } from 'react';
import { apiDownload } from './api';
import { CopyButton, ErrorPanel, Modal, Skeleton } from './components';
import { IconDownload, IconExport } from './icons';
import type { ExportFile } from './types';
import { downloadText, fmtBytes } from './util';
import { t } from './i18n';

interface Props {
  format: string;
  onFormatChange: (format: string) => void;
  files: ExportFile[];
  loading: boolean;
  error: string | null;
  onReload: () => void;
  onClose: () => void;
}

const FORMATS = [
  { id: 'openapi', label: 'OpenAPI 3.1', desc: "端点契约、Schema 推断与示例响应" },
  { id: 'pytest', label: 'pytest', desc: "有状态端到端回归脚本（含 WS/SSE 断言）" },
  { id: 'k6', label: 'k6', desc: "负载与混沌压测脚本" },
  { id: 'postman', label: 'Postman v2.1', desc: "Postman Collection v2.1（含变量、请求与示例响应）" },
  { id: 'rules', label: 'Rules YAML', desc: ".wiretwin-rules.yaml 噪声规则覆写，可直接接入 CI" },
];

export function ExportModal({ format, onFormatChange, files, loading, error, onReload, onClose }: Props) {
  const [active, setActive] = useState(0);
  const [dlError, setDlError] = useState<string | null>(null);
  useEffect(() => {
    setActive(0);
    setDlError(null);
  }, [files, format]);
  const downloadZip = async () => {
    setDlError(null);
    try {
      await apiDownload(`/api/export/${format}/download`, undefined, `wiretwin-${format}.zip`);
    } catch (err) {
      setDlError(err instanceof Error ? err.message : String(err));
    }
  };
  const file = files[Math.min(active, Math.max(0, files.length - 1))];
  return (
    <Modal title={t("导出契约与测试资产")} subtitle={t("由当前会话真实流量与噪声规则实时生成；支持单个下载或 ZIP 打包")} onClose={onClose} wide>
      <div className="export-formats">
        {FORMATS.map((f) => (
          <button key={f.id} className={`export-format ${format === f.id ? 'active' : ''}`} onClick={() => onFormatChange(f.id)}>
            <span className="export-format-title"><IconExport size={15} /> {f.label}</span>
            <span className="export-format-desc">{t(f.desc)}</span>
          </button>
        ))}
      </div>
      {loading ? (
        <div className="export-loading"><Skeleton height={38} radius={8} /><Skeleton height={240} radius={10} /></div>
      ) : error ? (
        <ErrorPanel title={t("导出失败")} message={error} onRetry={onReload} />
      ) : files.length === 0 ? (
        <div className="muted">{t("暂无生成文件。")}</div>
      ) : (
        <div className="export-body">
          <div className="export-files">
            {files.map((f, i) => (
              <button key={f.name} className={`export-file ${i === active ? 'active' : ''}`} onClick={() => setActive(i)}>
                <span className="mono export-file-name">{f.name}</span>
                <span className="muted small">{fmtBytes(new TextEncoder().encode(f.content).length)}</span>
              </button>
            ))}
          </div>
          <div className="export-preview">
            <div className="export-preview-head">
              <div>
                <span className="mono strong">{file?.name}</span>
                <span className="muted small"> · {file?.content_type}</span>
              </div>
              <div className="export-actions">
                {file && <CopyButton text={file.content} label={t("复制内容")} />}
                {file && <button className="btn btn-sm" onClick={() => downloadText(file.name, file.content)}><IconDownload size={14} /> {t(" 下载文件")}</button>}
                <button className="btn btn-sm btn-primary" onClick={() => { void downloadZip(); }}><IconDownload size={14} /> {t(" 下载 ZIP 包")}</button>
              </div>
            </div>
            {dlError && <div className="inline-error">{t("下载失败：")}{dlError}</div>}
            <pre className="export-code mono">{file?.content || ''}</pre>
          </div>
        </div>
      )}
    </Modal>
  );
}
