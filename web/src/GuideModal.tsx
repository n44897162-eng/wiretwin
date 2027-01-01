import { Badge, Modal } from './components';
import { IconActivity, IconChaos, IconCheck, IconCommand, IconDiff, IconEndpoints, IconExport, IconGraph, IconHelp, IconOverview, IconTerminal, IconTraffic } from './icons';
import type { ViewKey } from './types';
import { t } from './i18n';

interface Props {
  onClose: () => void;
  onNavigate: (view: ViewKey) => void;
}

const flow = () => [
  { step: '01', title: t("采集会话"), desc: t("在「会话、录制与 Mock」切换 .wt、拖入 HAR/.wt，或启动一键录制代理；也可以导入已有会话。") },
  { step: '02', title: t("看懂流量"), desc: t("用「会话总览」看健康分与告警，在「端点目录」「因果图谱」「瀑布流与流」定位请求、字段依赖与流式响应。") },
  { step: '03', title: t("语义差分"), desc: t("在「语义差分」填写 Target A（基线）与 Target B（候选）运行多轮回放，按字段查看回归并标记噪声。") },
  { step: '04', title: t("复现与交付"), desc: t("用「混沌与遥测」注入故障、编辑重放验证修复，导出最小复现包、OpenAPI、pytest、k6 或噪声规则 YAML。") },
];

const viewCards = (): { key: ViewKey; icon: JSX.Element; title: string; what: string; start: string }[] => [
  {
    key: 'overview', icon: <IconOverview size={18} />, title: t("会话总览"),
    what: t("一页看清请求数、端点数、因果边、健康分、协议占比、延迟分布与活跃回归；接入趋势库后还会显示历史基线与连续退化告警。"),
    start: t("先看健康分和活跃回归，再点击告警或趋势进入对应视图。"),
  },
  {
    key: 'endpoints', icon: <IconEndpoints size={18} />, title: t("端点目录"),
    what: t("把录制流量按 URL 模板聚类成端点，汇总方法、状态码、平均/P95 延迟、内容类型与样本交换。"),
    start: t("搜索或点击端点查看契约详情，再打开对应瀑布流请求。"),
  },
  {
    key: 'graph', icon: <IconGraph size={18} />, title: t("因果图谱"),
    what: t("展示跨请求的字段级依赖（因果 DAG）与状态机（FSM），说明「上一个响应的哪个字段驱动了下一个请求」。"),
    start: t("点击节点或连线查看字段映射、置信度与样本值；可切换因果/FSM 模式。"),
  },
  {
    key: 'traffic', icon: <IconTraffic size={18} />, title: t("瀑布流与流"),
    what: t("按时间轴展示请求，支持协议/状态/耗时/关键词/仅回归/仅噪声筛选；选中后可查看 SSE 语义重组、WS 气泡、gRPC 帧、LLM 语义与 Hex。"),
    start: t("点击任意请求行；多选请求可导出最小复现包，右侧 Inspector 支持 Copy-as-Code 与编辑重放。"),
  },
  {
    key: 'diff', icon: <IconDiff size={18} />, title: t("语义差分"),
    what: t("对基线 A 与候选 B 做多轮回放与语义比较，区分状态变更、类型漂移、Schema 破坏、值变更与延迟/TTFT 退化，并自动屏蔽动态噪声。"),
    start: t("填写两个目标地址后点击「发起差分」；对噪声字段可标记 ignore/strong，规则可导出 YAML。"),
  },
  {
    key: 'shadow', icon: <IconActivity size={18} />, title: t("实时影子差分"),
    what: t("在 Studio 内启动本机回环影子代理，同步转发主流量至 Primary 并异步镜像至 Candidate 做语义对比，支持采样、背压丢弃与报告导出。"),
    start: t("填写 Primary 与 Candidate 地址并启动，即可实时观测活跃差异流与各端点延迟变化。"),
  },
  {
    key: 'chaos', icon: <IconChaos size={18} />, title: t("混沌与遥测"),
    what: t("通过表单或 YAML 注入 429/5xx、UTF-8 拆包、TCP 截断、长尾延迟、带宽限制与时钟偏移，并实时观察 RPS、状态码与故障计数。"),
    start: t("启动内嵌回放后向回放地址发请求，或运行导出的 pytest/k6；修改配置后点击应用即可热更新。"),
  },
  {
    key: 'sessions', icon: <IconTerminal size={18} />, title: t("会话、录制与 Mock"),
    what: t("管理 .wt 会话列表与切换；在 Studio 内启动 loopback 录制代理、导入 HAR/.wt；可视化编辑 Mock 响应模板并热应用到内嵌回放。"),
    start: t("从已有请求载入 Mock 模板，保存后立即生效；录制中会锁定会话切换与导入，停止后自动打开新会话。"),
  },
];

export function GuideModal({ onClose, onNavigate }: Props) {
  return (
    <Modal title={t("WireTwin Studio 功能指南")} subtitle={t("从真实流量到可验证契约：每个视图做什么、先从哪里开始")} onClose={onClose} wide>
      <div className="guide-intro">
        <div className="guide-intro-icon"><IconHelp size={22} /></div>
        <div>
          <b>{t("WireTwin 把一次真实访问变成可回放、可比较、可交付的回归资产。")}</b>
          <p className="muted small">{t("所有数据都在本机处理，不依赖外部 CDN；界面左侧是视图导航，右侧 Inspector 显示当前选中对象的细节，底部 Dock 展示实时日志与流量摘要。")}</p>
        </div>
      </div>

      <div className="guide-flow">
        {flow().map((s) => (
          <div className="guide-step" key={s.step}>
            <span className="guide-step-no mono">{s.step}</span>
            <b>{s.title}</b>
            <span className="muted small">{s.desc}</span>
          </div>
        ))}
      </div>

      <div className="guide-section-head">
        <h3>{t("八个视图分别做什么")}</h3>
        <span className="muted small">{t("点击卡片直接前往对应视图")}</span>
      </div>
      <div className="guide-grid">
        {viewCards().map((card) => (
          <button key={card.key} className="guide-card" onClick={() => onNavigate(card.key)} title={t("前往 {0}", [card.title])}>
            <div className="guide-card-head">
              <span className="guide-card-icon">{card.icon}</span>
              <b>{card.title}</b>
            </div>
            <p>{card.what}</p>
            <span className="guide-card-start"><IconCheck size={13} /> {card.start}</span>
          </button>
        ))}
      </div>

      <div className="guide-legend">
        <div className="guide-legend-item">
          <Badge tone="ok">{t("健康分 ≥ 80")}</Badge>
          <span>{t("整体稳定；低于 50 会转为告警色，通常是活跃 breaking 回归导致。")}</span>
        </div>
        <div className="guide-legend-item">
          <Badge tone="break">BREAKING</Badge>
          <span>{t("契约破坏性差异（缺失、类型漂移、Schema 破坏、状态码变更），优先处理。")}</span>
        </div>
        <div className="guide-legend-item">
          <Badge tone="noise">{t("噪声")}</Badge>
          <span>{t("被动态噪声模型或 ignore 规则屏蔽的差异，仍可在「含噪声字段」中查看。")}</span>
        </div>
        <div className="guide-legend-item">
          <Badge tone="info">{t("退出码")}</Badge>
          <span>{t("CLI 差分退出码 0=无活跃回归，1=存在回归，2=参数或运行错误，可直接接入 CI。")}</span>
        </div>
      </div>

      <div className="guide-shortcuts">
        <span><kbd>Ctrl/⌘</kbd>+<kbd>K</kbd> {t(" 命令面板")}</span>
        <span><kbd>/</kbd> {t(" 搜索请求")}</span>
        <span><kbd>j</kbd>/<kbd>k</kbd> {t(" 上下选择请求")}</span>
        <span><kbd>?</kbd> {t(" 打开本指南")}</span>
        <span><kbd>Esc</kbd> {t(" 关闭弹层/检查器")}</span>
        <span><IconExport size={13} /> {t(" 右上角导出契约与脚本")}</span>
      </div>

      <div className="guide-footer">
        <span className="muted small"><IconCommand size={13} /> {t(" 随时可从左侧「指南」或命令面板重新打开")}</span>
        <button className="btn btn-primary" onClick={onClose}>{t("开始使用")}</button>
      </div>
    </Modal>
  );
}
