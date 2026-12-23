import { defineConfig } from 'vitepress'

const base = process.env.DOCS_BASE || '/xiaoheiFS/guide/'
const sidebar = [
  {
    text: '开始使用',
    items: [
      { text: '开通第一台云服务器', link: '/start/first' },
      { text: '安装财务系统', link: '/start/install' },
      { text: '部署、备份与升级', link: '/start/deploy' },
      { text: '常见问题排查', link: '/start/faq' }
    ]
  },
  {
    text: '管理后台',
    items: [
      { text: '系统更新与回滚', link: '/admin/update' },
      { text: '站点与登录安全', link: '/admin/site' },
      { text: '售卖目录与月费', link: '/admin/catalog' },
      { text: '订单、钱包与收入', link: '/admin/orders' },
      { text: '用户、优惠与客服', link: '/admin/users' },
      { text: '实例与生命周期', link: '/admin/vps' },
      { text: '官网与内容发布', link: '/admin/cms' },
      { text: '消息通知与集成', link: '/admin/notify' },
      { text: '权限、审计与探针', link: '/admin/ops' }
    ]
  },
  {
    text: '用户控制台',
    items: [
      { text: '注册、认证与工单', link: '/user/account' },
      { text: '购买、付款与充值', link: '/user/buy' },
      { text: '连接、维护与续费', link: '/user/vps' },
      { text: '手机访问与客户端', link: '/user/mobile' }
    ]
  },
  {
    text: '插件对接',
    items: [
      { text: '插件中心与独立更新', link: '/plugins/market' },
      { text: '管理员 App 操作确认', link: '/plugins/app-operations' },
      { text: '选插件与管理实例', link: '/plugins/overview' },
      { text: '轻舟与 OpenIDCS', link: '/plugins/lightboat' },
      { text: '小黑财务代理', link: '/plugins/proxy' },
      { text: '魔方财务代理', link: '/plugins/mofang' },
      { text: '魔方云主控', link: '/plugins/cloud' },
      { text: '支付宝、微信与易支付', link: '/plugins/payment' },
      { text: '短信与实名认证', link: '/plugins/identity' }
    ]
  },
  {
    text: '开发参考',
    items: [
      { text: '编写第一个插件', link: '/dev/plugin' },
      { text: '业务接口与联调', link: '/dev/rpc' },
      { text: '开放 API 与鉴权', link: '/dev/api' },
      { text: '管理员 App 登录确认', link: '/dev/admin-approval' }
    ]
  }
]

export default defineConfig({
  title: '小黑云财务',
  description: 'xiaoheiFS 中文使用手册，安装部署、商品定价、支付、自动开通与插件开发。',
  lang: 'zh-CN',
  base,
  head: [['link', { rel: 'icon', href: base + 'mark.svg' }]],
  markdown: { image: { lazyLoading: true } },
  themeConfig: {
    logo: '/mark.svg',
    nav: sidebar.map(section => ({
      text: section.text,
      link: section.items[0].link,
      activeMatch: '^/' + section.items[0].link.split('/')[1] + '/'
    })),
    sidebar,
    socialLinks: [{ icon: 'github', link: 'https://github.com/danvei233/xiaoheiFS' }],
    outline: { level: [2, 3], label: '本页目录' },
    docFooter: { prev: '上一篇', next: '下一篇' },
    darkModeSwitchLabel: '外观',
    lightModeSwitchTitle: '切换到浅色',
    darkModeSwitchTitle: '切换到深色',
    sidebarMenuLabel: '全部文档',
    returnToTopLabel: '返回顶部',
    skipToContentLabel: '跳到正文',
    notFound: {
      title: '没有找到这篇说明',
      quote: '链接可能已经变更。可以按 Ctrl + K 搜索功能名称。',
      linkLabel: '回到文档首页',
      linkText: '回到文档首页'
    },
    search: {
      provider: 'local',
      options: {
        miniSearch: {
          // Keep plugin identifiers searchable alongside unspaced Chinese text.
          options: {
            tokenize: (value: string) => value.match(/[a-zA-Z0-9_]+|[\u3400-\u9fff]/g) || []
          },
          searchOptions: { combineWith: 'AND', prefix: true, fuzzy: false }
        },
        translations: {
          button: { buttonText: '搜索文档', buttonAriaLabel: '搜索文档' },
          modal: {
            displayDetails: '显示详情', resetButtonTitle: '清空搜索', backButtonTitle: '返回',
            noResultsText: '未找到相关内容',
            footer: { selectText: '打开', navigateText: '切换', closeText: '关闭' }
          }
        }
      }
    }
  }
})
