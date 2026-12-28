export interface Source {
  source_id: string;
  enabled: boolean;
  url: string;
  priority: number;
}
export interface Choice {
  Mode: string;
  Source: string;
  Skip?: string;
  Locked?: boolean;
}
export interface Settings extends Choice {
  Index: string;
  Channel: string;
  Keep: number;
  Mirrors: Source[];
  AllowLocal: boolean;
  Preferences: Record<string, Choice>;
}
export interface Asset {
  Size: number;
  SHA256: string;
  key_id: string;
  Filename: string;
  Sources: Source[];
}
export interface Version {
  Version: string;
  Tag: string;
  Commit: string;
  Published: string;
  Readme: string;
  Notes: string;
  Capabilities: unknown;
  Platforms: Record<string, Asset>;
}
export interface Item {
  ID: string;
  plugin_id: string;
  Category: string;
  Title: string;
  Summary: string;
  Author: string;
  Publisher: string;
  Icon: string;
  Repo: string;
  Host: string;
  License: string;
  external_cost: string;
  Keywords: string[];
  Permissions: string[];
  Protocol: number;
  Versions: Version[];
  Discussion: number;
  Latest: string;
  Newest: string;
  Update: boolean;
  Current: string;
  Signature: string;
  Warning: string;
  Backups: { ID: string; Date: number; Version: string }[];
  Revoked: Record<string, string>;
  Withdrawn: boolean;
}
export interface Job {
  ID: string;
  Version: string;
  Phase: string;
  Plugin: string;
  Source: string;
  Error: string;
  Started: number;
  Ended: number;
  Bytes: number;
  Size: number;
  Failures: string[];
}
export interface Plan {
  ID: string;
  Token: string;
  Version: string;
  Platform: string;
  Current: string;
  Action: string;
  Sources: Source[];
  Size: number;
  Instances: number;
  Active: number;
  Digest: string;
  Signature: string;
  Until: number;
}
export interface View {
  Checking?: boolean;
  CheckFailed?: boolean;
  Config: Settings;
  Platform: string;
  Host: string;
  LastCheck: number;
  Expires: number;
  Sequence: number;
  Security: number;
  Items: Item[];
  Local: { ID: string; Version: string; Hash: string; Status: string }[];
  Jobs: Job[];
  Network: { Source: string; Latency: number; Error: string }[];
}
export interface Review {
  user: string;
  body: string;
  stars: number;
  owner_stars?: number;
  upvotes?: number;
  version: string;
  time: string;
  url: string;
  replies: { user: string; body: string }[];
}
export const categories: Record<string, string> = {
  automation: '自动化',
  payment: '支付',
  sms: '短信',
  kyc: '实名认证',
};
export const modes = [
  { label: '自动选源', value: 'auto' },
  { label: '优先指定，失败切换', value: 'prefer' },
  { label: '仅使用指定源', value: 'only' },
];
export const formatDate = (unix: number) => (unix ? new Date(unix * 1000).toLocaleString() : '尚未同步');
export const size = (n: number) => (n ? (n / 1048576).toFixed(2) + ' MB' : '本地备份');
// Filters reflect the stars displayed on the comment. Only community scores count toward the average.
export function displayedStars(row: Review) {
  return row.stars || row.owner_stars || 0;
}
export function rating(rows: Review[] = []) {
  const scored = rows.filter((r) => r.stars > 0);
  return scored.length
    ? (scored.reduce((n, r) => n + r.stars, 0) / scored.length).toFixed(1) + ' 分 · ' + scored.length + ' 人'
    : rows.some((r) => r.owner_stars) ? '暂无社区评分' : '暂无评分';
}
