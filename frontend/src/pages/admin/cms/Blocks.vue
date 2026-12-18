<template>
  <div class="cms-blocks-page">
    <div class="page-header">
      <h1 class="page-title">页面模块</h1>
      <t-button theme="primary" variant="base" @click="openCreateModal">
        <template #icon><PlusOutlined /></template> 新建模块
      </t-button>
    </div>
    <ProTable
      :columns="columns"
      :data-source="blocks"
      :loading="loading"
      :pagination="pagination"
      @change="handleTableChange"
      row-key="id"
    >
      <template #toolbar>
        <t-select
          v-model="filters.page"
          placeholder="页面筛选"
          style="width: 150px"
          clearable
          @change="handleFilterChange"
        >
          <t-option value="" label="全部页面">全部页面</t-option>
          <t-option value="home" label="首页">首页</t-option>
          <t-option value="products" label="产品页">产品页</t-option>
          <t-option value="docs" label="文档页">文档页</t-option>
          <t-option value="announcements" label="公告页">公告页</t-option>
          <t-option value="activities" label="活动页">活动页</t-option>
          <t-option value="tutorials" label="教程页">教程页</t-option>
          <t-option value="help" label="帮助页">帮助页</t-option>
          <t-option value="footer" label="Footer">Footer</t-option>
        </t-select>
        <t-select
          v-model="filters.type"
          style="width: 145px"
          placeholder="模块类型"
          clearable
          @change="handleFilterChange"
          :options="Object.entries(typeLabels).map(([value, label]) => ({ value, label }))"
      /></template>
      <template #bodyCell="{ column, record }">
        <template v-if="column.key === 'type'">{{ typeLabels[record.type] || record.type }}</template>
        <template v-else-if="column.key === 'page'">{{ pageLabels[record.page] || record.page }}</template>
        <template v-else-if="column.key === 'visible'">
          <t-switch :value="record.visible" @change="(checked: boolean) => handleToggle(record, checked)" />
        </template>
        <template v-else-if="column.key === 'actions'">
          <t-space>
            <t-button theme="primary" variant="text" size="small" @click="openEditModal(record)">
              编辑
            </t-button>
            <t-popconfirm content="确定要删除此块吗？" @confirm="handleDelete(record)">
              <t-button theme="danger" variant="text" size="small"> 删除 </t-button>
            </t-popconfirm>
          </t-space>
        </template>
      </template>
    </ProTable>
    <!-- Create/Edit Modal -->
    <t-dialog
      v-model:visible="modalVisible"
      :header="isEditing ? '编辑模块' : '新建模块'"
      @confirm="handleSubmit"
      :confirm-loading="submitting"
      placement="center"
      width="min(1320px, 96vw)"
      confirm-btn="保存模块"
      :close-on-overlay-click="false"
      :destroy-on-close="true"
    >
      <div class="editor-layout">
        <div class="editor-form">
          <t-form :data="form" label-align="top">
            <t-row :gutter="16">
              <t-col :xs="12" :sm="6">
                <t-form-item label="页面">
                  <t-select v-model="form.page">
                    <t-option value="home" label="首页">首页</t-option>
                    <t-option value="products" label="产品页">产品页</t-option>
                    <t-option value="docs" label="文档页">文档页</t-option>
                    <t-option value="announcements" label="公告页">公告页</t-option>
                    <t-option value="activities" label="活动页">活动页</t-option>
                    <t-option value="tutorials" label="教程页">教程页</t-option>
                    <t-option value="help" label="帮助页">帮助页</t-option>
                    <t-option value="footer" label="Footer">Footer</t-option>
                  </t-select>
                </t-form-item>
              </t-col>
              <t-col :xs="12" :sm="6">
                <t-form-item label="类型">
                  <t-select v-model="form.type" :options="typeOptions" />
                </t-form-item>
              </t-col>
            </t-row>
            <t-form-item label="标题">
              <t-input v-model="form.title" />
            </t-form-item>
            <t-form-item label="副标题">
              <t-input v-model="form.subtitle" />
            </t-form-item>
            <t-form-item
              label="内容JSON"
              v-if="!structuredTypes.includes(form.type) && form.type !== 'custom_html'"
            >
              <t-textarea v-model="form.content_json" :rows="6" placeholder='{"items": [...]}' />
            </t-form-item>
            <template v-if="form.page === 'home' && form.type === 'hero'">
              <t-form-item label="徽标文案">
                <t-input v-model="formContent.hero.badge" />
              </t-form-item>
              <t-form-item label="标题第一行">
                <t-input v-model="formContent.hero.title1" />
              </t-form-item>
              <t-form-item label="副标题">
                <t-textarea v-model="formContent.hero.subtitle" :rows="2" />
              </t-form-item>
              <t-row :gutter="16">
                <t-col :xs="12" :sm="6">
                  <t-form-item label="主按钮文案">
                    <t-input v-model="formContent.hero.primary_button_text" />
                  </t-form-item>
                </t-col>
                <t-col :xs="12" :sm="6">
                  <t-form-item label="主按钮链接">
                    <t-input v-model="formContent.hero.primary_button_link" />
                  </t-form-item>
                </t-col>
              </t-row>
              <t-row :gutter="16">
                <t-col :xs="12" :sm="6">
                  <t-form-item label="次按钮文案">
                    <t-input v-model="formContent.hero.secondary_button_text" />
                  </t-form-item>
                </t-col>
                <t-col :xs="12" :sm="6">
                  <t-form-item label="次按钮链接">
                    <t-input v-model="formContent.hero.secondary_button_link" />
                  </t-form-item>
                </t-col>
              </t-row>
              <t-form-item label="打字机词组">
                <div class="form-list">
                  <div
                    class="form-list-item"
                    v-for="(word, index) in formContent.hero.typewriter_words"
                    :key="index"
                  >
                    <t-input v-model="formContent.hero.typewriter_words[index]" />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.hero.typewriter_words, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="addListItem(formContent.hero.typewriter_words, '')"
                    >新增词组</t-button
                  >
                </div>
              </t-form-item>
              <t-form-item label="浮动卡片">
                <div class="form-list">
                  <div class="form-list-item" v-for="(card, index) in formContent.hero.cards" :key="index">
                    <t-input v-model="card.title" placeholder="标题" />
                    <t-input v-model="card.desc" placeholder="描述" />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.hero.cards, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="
                      addListItem(formContent.hero.cards, {
                        title: '',
                        desc: '',
                      })
                    "
                    >新增卡片</t-button
                  >
                </div>
              </t-form-item>
              <t-form-item label="统计数据（Hero 内）">
                <div class="form-list">
                  <div class="form-list-item" v-for="(stat, index) in formContent.hero.stats" :key="index">
                    <t-input-number theme="normal" v-model="stat.value" :min="0" style="width: 120px" />
                    <t-input v-model="stat.suffix" placeholder="后缀" style="width: 80px" />
                    <t-input v-model="stat.label" placeholder="标签" />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.hero.stats, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="
                      addListItem(formContent.hero.stats, {
                        value: 0,
                        suffix: '',
                        label: '',
                      })
                    "
                    >新增统计</t-button
                  >
                </div>
              </t-form-item>
            </template>
            <template v-if="form.type === 'stats'">
              <t-form-item label="统计数据">
                <div class="form-list">
                  <div class="form-list-item" v-for="(stat, index) in formContent.stats.items" :key="index">
                    <t-input-number theme="normal" v-model="stat.value" :min="0" style="width: 120px" />
                    <t-input v-model="stat.suffix" placeholder="后缀" style="width: 80px" />
                    <t-input v-model="stat.label" placeholder="标签" />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.stats.items, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="
                      addListItem(formContent.stats.items, {
                        value: 0,
                        suffix: '',
                        label: '',
                      })
                    "
                    >新增统计</t-button
                  >
                </div>
              </t-form-item>
            </template>
            <template v-if="form.page === 'home' && form.type === 'features'">
              <t-form-item label="模块徽标">
                <t-input v-model="formContent.features.badge" />
              </t-form-item>
              <t-form-item label="模块标题">
                <t-input v-model="formContent.features.title" />
              </t-form-item>
              <t-form-item label="模块描述">
                <t-textarea v-model="formContent.features.desc" :rows="2" />
              </t-form-item>
              <t-form-item label="特性卡片">
                <div class="form-list">
                  <div
                    class="form-list-item"
                    v-for="(item, index) in formContent.features.items"
                    :key="index"
                  >
                    <t-input v-model="item.title" placeholder="标题" />
                    <t-input v-model="item.url" placeholder="跳转链接" />
                    <t-textarea
                      v-model="item.description"
                      :autosize="{ minRows: 2, maxRows: 5 }"
                      placeholder="描述"
                    />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.features.items, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="
                      addListItem(formContent.features.items, {
                        title: '',
                        description: '',
                      })
                    "
                    >新增卡片</t-button
                  >
                </div>
              </t-form-item>
            </template>
            <template v-if="form.page === 'home' && form.type === 'products'">
              <t-form-item label="模块徽标">
                <t-input v-model="formContent.products.badge" />
              </t-form-item>
              <t-form-item label="模块标题">
                <t-input v-model="formContent.products.title" />
              </t-form-item>
              <t-form-item label="产品卡片">
                <div class="form-list">
                  <div
                    class="form-list-item"
                    v-for="(item, index) in formContent.products.items"
                    :key="index"
                  >
                    <t-input v-model="item.tag" placeholder="标签" style="width: 100px" />
                    <t-input v-model="item.title" placeholder="标题" />
                    <t-input v-model="item.cta_url" placeholder="选购链接" />
                    <t-textarea
                      v-model="item.description"
                      :autosize="{ minRows: 2, maxRows: 5 }"
                      placeholder="描述"
                    />
                    <t-input v-model="item.price" placeholder="价格" style="width: 120px" />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.products.items, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="
                      addListItem(formContent.products.items, {
                        tag: '',
                        title: '',
                        description: '',
                        price: '',
                      })
                    "
                    >新增产品</t-button
                  >
                </div>
              </t-form-item>
            </template>
            <template v-if="form.page === 'home' && form.type === 'cta'">
              <t-form-item label="标题">
                <t-input v-model="formContent.cta.title" />
              </t-form-item>
              <t-form-item label="描述">
                <t-textarea v-model="formContent.cta.desc" :rows="2" />
              </t-form-item>
              <t-row :gutter="16">
                <t-col :xs="12" :sm="6">
                  <t-form-item label="按钮文案">
                    <t-input v-model="formContent.cta.button_text" />
                  </t-form-item>
                </t-col>
                <t-col :xs="12" :sm="6">
                  <t-form-item label="按钮链接">
                    <t-input v-model="formContent.cta.button_link" />
                  </t-form-item>
                </t-col>
              </t-row>
              <t-form-item label="亮点列表">
                <div class="form-list">
                  <div class="form-list-item" v-for="(item, index) in formContent.cta.features" :key="index">
                    <t-input v-model="formContent.cta.features[index]" />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.cta.features, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="addListItem(formContent.cta.features, '')"
                    >新增亮点</t-button
                  >
                </div>
              </t-form-item>
            </template>
            <template v-if="form.page === 'products' && form.type === 'hero'">
              <t-form-item label="徽标文案">
                <t-input v-model="formContent.productsHero.badge" />
              </t-form-item>
              <t-form-item label="标题">
                <t-input v-model="formContent.productsHero.title" />
              </t-form-item>
              <t-form-item label="副标题">
                <t-textarea v-model="formContent.productsHero.subtitle" :rows="2" />
              </t-form-item>
              <t-form-item label="卖点列表">
                <div class="form-list">
                  <div
                    class="form-list-item"
                    v-for="(item, index) in formContent.productsHero.features"
                    :key="index"
                  >
                    <t-input v-model="formContent.productsHero.features[index]" />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.productsHero.features, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="addListItem(formContent.productsHero.features, '')"
                    >新增卖点</t-button
                  >
                </div>
              </t-form-item>
            </template>
            <template
              v-if="
                (form.page === 'docs' ||
                  form.page === 'announcements' ||
                  form.page === 'activities' ||
                  form.page === 'tutorials') &&
                form.type === 'hero'
              "
            >
              <t-form-item label="标题">
                <t-input v-model="formContent.docsHero.title" />
              </t-form-item>
              <t-form-item label="副标题">
                <t-textarea v-model="formContent.docsHero.subtitle" :rows="2" />
              </t-form-item>
            </template>
            <template
              v-if="
                (form.page === 'docs' ||
                  form.page === 'announcements' ||
                  form.page === 'activities' ||
                  form.page === 'tutorials') &&
                form.type === 'resources'
              "
            >
              <t-form-item label="模块标题">
                <t-input v-model="formContent.docsResources.title" />
              </t-form-item>
              <t-form-item label="资源卡片">
                <div class="form-list">
                  <div
                    class="form-list-item"
                    v-for="(item, index) in formContent.docsResources.items"
                    :key="index"
                  >
                    <t-select v-model="item.icon_key" style="width: 120px">
                      <t-option value="book" label="book">book</t-option>
                      <t-option value="video" label="video">video</t-option>
                      <t-option value="code" label="code">code</t-option>
                      <t-option value="chat" label="chat">chat</t-option>
                    </t-select>
                    <t-input v-model="item.title" placeholder="标题" />
                    <t-input v-model="item.description" placeholder="描述" />
                    <t-input v-model="item.url" placeholder="链接" />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.docsResources.items, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="
                      addListItem(formContent.docsResources.items, {
                        icon_key: 'book',
                        title: '',
                        description: '',
                        url: '#',
                      })
                    "
                    >新增资源</t-button
                  >
                </div>
              </t-form-item>
            </template>

            <template v-if="form.page === 'help' && form.type === 'help_hero'">
              <t-form-item label="徽标文案">
                <t-input v-model="formContent.helpHero.badge" />
              </t-form-item>
              <t-form-item label="标题（前半）">
                <t-input v-model="formContent.helpHero.title_main" />
              </t-form-item>
              <t-form-item label="标题（渐变）">
                <t-input v-model="formContent.helpHero.title_gradient" />
              </t-form-item>
              <t-form-item label="副标题">
                <t-textarea v-model="formContent.helpHero.subtitle" :rows="2" />
              </t-form-item>
              <t-form-item label="搜索占位符">
                <t-input v-model="formContent.helpHero.search_placeholder" />
              </t-form-item>
              <t-form-item label="顶部统计">
                <div class="form-list">
                  <div
                    class="form-list-item"
                    v-for="(item, index) in formContent.helpHero.quick_stats"
                    :key="index"
                  >
                    <t-input v-model="item.value" placeholder="值" style="width: 140px" />
                    <t-input v-model="item.label" placeholder="标签" />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.helpHero.quick_stats, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="addListItem(formContent.helpHero.quick_stats, { value: '', label: '' })"
                    >新增统计</t-button
                  >
                </div>
              </t-form-item>
            </template>

            <template v-if="form.page === 'help' && form.type === 'help_actions'">
              <t-form-item label="快捷卡片">
                <div class="form-list">
                  <div
                    class="form-list-item"
                    v-for="(item, index) in formContent.helpActions.cards"
                    :key="index"
                  >
                    <t-select v-model="item.key" style="width: 140px">
                      <t-option value="docs" label="docs">docs</t-option>
                      <t-option value="tickets" label="tickets">tickets</t-option>
                      <t-option value="announcements" label="announcements">announcements</t-option>
                      <t-option value="contact" label="contact">contact</t-option>
                    </t-select>
                    <t-input v-model="item.title" placeholder="标题" />
                    <t-input v-model="item.description" placeholder="描述" />
                    <t-input v-model="item.url" placeholder="链接/URL" />
                    <t-input
                      v-if="item.key === 'tickets'"
                      v-model="item.guest_url"
                      placeholder="未登录跳转"
                    />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.helpActions.cards, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="
                      addListItem(formContent.helpActions.cards, {
                        key: 'docs',
                        title: '',
                        description: '',
                        url: '/docs',
                      })
                    "
                    >新增卡片</t-button
                  >
                </div>
              </t-form-item>
            </template>

            <template v-if="form.page === 'help' && form.type === 'help_faq'">
              <t-form-item label="模块标题">
                <t-input v-model="formContent.helpFaq.title" />
              </t-form-item>
              <t-form-item label="模块副标题">
                <t-input v-model="formContent.helpFaq.subtitle" />
              </t-form-item>
              <t-form-item label="分类Tabs">
                <div class="form-list">
                  <div
                    class="form-list-item"
                    v-for="(item, index) in formContent.helpFaq.categories"
                    :key="index"
                  >
                    <t-select v-model="item.key" style="width: 140px">
                      <t-option value="all" label="all">all</t-option>
                      <t-option value="account" label="account">account</t-option>
                      <t-option value="payment" label="payment">payment</t-option>
                      <t-option value="vps" label="vps">vps</t-option>
                      <t-option value="billing" label="billing">billing</t-option>
                    </t-select>
                    <t-input v-model="item.label" placeholder="显示名称" />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.helpFaq.categories, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="addListItem(formContent.helpFaq.categories, { key: 'all', label: '' })"
                    >新增分类</t-button
                  >
                </div>
              </t-form-item>
              <t-form-item label="FAQ 列表">
                <div class="form-list">
                  <div class="form-list-item" v-for="(item, index) in formContent.helpFaq.faqs" :key="index">
                    <t-select v-model="item.category" style="width: 140px">
                      <t-option value="account" label="account">account</t-option>
                      <t-option value="payment" label="payment">payment</t-option>
                      <t-option value="vps" label="vps">vps</t-option>
                      <t-option value="billing" label="billing">billing</t-option>
                    </t-select>
                    <t-input v-model="item.question" placeholder="问题" />
                    <t-textarea v-model="item.answer" :rows="2" placeholder="答案" />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.helpFaq.faqs, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="
                      addListItem(formContent.helpFaq.faqs, { category: 'account', question: '', answer: '' })
                    "
                    >新增 FAQ</t-button
                  >
                </div>
              </t-form-item>
            </template>

            <template v-if="form.page === 'help' && form.type === 'help_contact'">
              <t-form-item label="标题">
                <t-input v-model="formContent.helpContact.title" />
              </t-form-item>
              <t-form-item label="说明">
                <t-textarea v-model="formContent.helpContact.description" :rows="2" />
              </t-form-item>
              <t-form-item label="联系渠道">
                <div class="form-list">
                  <div
                    class="form-list-item"
                    v-for="(item, index) in formContent.helpContact.channels"
                    :key="index"
                  >
                    <t-select v-model="item.key" style="width: 140px">
                      <t-option value="chat" label="chat">chat</t-option>
                      <t-option value="mail" label="mail">mail</t-option>
                      <t-option value="tickets" label="tickets">tickets</t-option>
                    </t-select>
                    <t-input v-model="item.title" placeholder="标题" />
                    <t-input v-model="item.subtitle" placeholder="副标题" />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.helpContact.channels, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="
                      addListItem(formContent.helpContact.channels, { key: 'chat', title: '', subtitle: '' })
                    "
                    >新增渠道</t-button
                  >
                </div>
              </t-form-item>
              <t-form-item label="CTA 标题">
                <t-input v-model="formContent.helpContact.cta_title" />
              </t-form-item>
              <t-form-item label="CTA 文案">
                <t-input v-model="formContent.helpContact.cta_desc" />
              </t-form-item>
              <t-form-item label="CTA 按钮">
                <t-row :gutter="16">
                  <t-col :xs="12" :sm="6">
                    <t-input v-model="formContent.helpContact.cta_button_text" placeholder="按钮文案" />
                  </t-col>
                  <t-col :xs="12" :sm="6">
                    <t-input v-model="formContent.helpContact.cta_url" placeholder="按钮链接" />
                  </t-col>
                </t-row>
              </t-form-item>
            </template>
            <template v-if="form.page === 'products' && form.type === 'calculator'">
              <t-form-item label="标题">
                <t-input v-model="formContent.productsCalculator.title" />
              </t-form-item>
              <t-form-item label="说明">
                <t-textarea v-model="formContent.productsCalculator.desc" :rows="2" />
              </t-form-item>
              <t-form-item label="场景列表">
                <div class="form-list">
                  <div
                    class="form-list-item"
                    v-for="(item, index) in formContent.productsCalculator.scenarios"
                    :key="index"
                  >
                    <t-input v-model="item.icon" placeholder="图标" style="width: 90px" />
                    <t-input v-model="item.name" placeholder="场景名称" />
                    <t-input v-model="item.recommended" placeholder="推荐配置" />
                    <t-input-number theme="normal" v-model="item.plan" :min="0" style="width: 80px" />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.productsCalculator.scenarios, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="
                      addListItem(formContent.productsCalculator.scenarios, {
                        icon: '',
                        name: '',
                        recommended: '',
                        plan: 0,
                      })
                    "
                    >新增场景</t-button
                  >
                </div>
              </t-form-item>
            </template>
            <template v-if="form.page === 'products' && form.type === 'pricing'">
              <t-form-item label="产品卡片">
                <div class="form-list">
                  <div
                    class="form-list-item column-group"
                    v-for="(item, index) in formContent.productsPricing.products"
                    :key="index"
                  >
                    <t-input v-model="item.icon" placeholder="icon" style="width: 120px" />
                    <t-input v-model="item.name" placeholder="名称" />
                    <t-textarea
                      v-model="item.description"
                      :autosize="{ minRows: 2, maxRows: 5 }"
                      placeholder="描述"
                    />
                    <t-input v-model="item.price" placeholder="价格" style="width: 120px" />
                    <t-input v-model="item.cta" placeholder="按钮文案" />
                    <t-switch v-model="item.recommended" />
                    <div class="nested-list">
                      <div class="form-list-item" v-for="(res, resIndex) in item.resources" :key="resIndex">
                        <t-input v-model="res.label" placeholder="资源名" style="width: 90px" />
                        <t-input v-model="res.value" placeholder="值" />
                        <t-input-number
                          theme="normal"
                          v-model="res.percent"
                          :min="0"
                          :max="100"
                          style="width: 80px"
                        />
                        <t-button
                          theme="danger"
                          variant="text"
                          @click="removeListItem(item.resources, resIndex)"
                          >删除</t-button
                        >
                      </div>
                      <t-button
                        theme="default"
                        variant="dashed"
                        @click="
                          addListItem(item.resources, {
                            label: '',
                            value: '',
                            percent: 0,
                          })
                        "
                        >新增资源</t-button
                      >
                    </div>
                    <div class="nested-list">
                      <div class="form-list-item" v-for="(feature, fIndex) in item.features" :key="fIndex">
                        <t-input v-model="item.features[fIndex]" />
                        <t-button theme="danger" variant="text" @click="removeListItem(item.features, fIndex)"
                          >删除</t-button
                        >
                      </div>
                      <t-button theme="default" variant="dashed" @click="addListItem(item.features, '')"
                        >新增特性</t-button
                      >
                    </div>
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.productsPricing.products, index)"
                      >删除产品</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="
                      addListItem(formContent.productsPricing.products, {
                        icon: 'cloud',
                        name: '',
                        description: '',
                        price: '',
                        recommended: false,
                        cta: '',
                        resources: [],
                        features: [],
                      })
                    "
                    >新增产品</t-button
                  >
                </div>
              </t-form-item>
            </template>
            <template v-if="form.page === 'products' && form.type === 'comparison'">
              <t-form-item label="标题">
                <t-input v-model="formContent.productsComparison.title" />
              </t-form-item>
              <t-form-item label="对比表">
                <div class="form-list">
                  <div
                    class="form-list-item column-group"
                    v-for="(row, index) in formContent.productsComparison.rows"
                    :key="index"
                  >
                    <t-input v-model="row.feature" placeholder="配置项" />
                    <div class="nested-list">
                      <div class="form-list-item" v-for="(val, vIndex) in row.values" :key="vIndex">
                        <t-input v-model="row.values[vIndex]" />
                        <t-button theme="danger" variant="text" @click="removeListItem(row.values, vIndex)"
                          >删除</t-button
                        >
                      </div>
                      <t-button theme="default" variant="dashed" @click="addListItem(row.values, '')"
                        >新增值</t-button
                      >
                    </div>
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.productsComparison.rows, index)"
                      >删除行</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="
                      addListItem(formContent.productsComparison.rows, {
                        feature: '',
                        values: [],
                      })
                    "
                    >新增行</t-button
                  >
                </div>
              </t-form-item>
            </template>
            <template v-if="form.page === 'products' && form.type === 'cta'">
              <t-form-item label="标题">
                <t-input v-model="formContent.productsCta.title" />
              </t-form-item>
              <t-form-item label="描述">
                <t-textarea v-model="formContent.productsCta.desc" :rows="2" />
              </t-form-item>
              <t-row :gutter="16">
                <t-col :xs="12" :sm="6">
                  <t-form-item label="按钮文案">
                    <t-input v-model="formContent.productsCta.contact_text" />
                  </t-form-item>
                </t-col>
                <t-col :xs="12" :sm="6">
                  <t-form-item label="按钮链接">
                    <t-input v-model="formContent.productsCta.contact_link" />
                  </t-form-item>
                </t-col>
              </t-row>
              <t-form-item label="邮箱">
                <t-input v-model="formContent.productsCta.email" />
              </t-form-item>
            </template>
            <template v-if="form.type === 'footer'">
              <t-form-item label="Footer 描述">
                <t-textarea v-model="formContent.footer.description" :rows="2" />
              </t-form-item>
              <t-form-item label="社交链接">
                <div class="form-list">
                  <div
                    class="form-list-item"
                    v-for="(item, index) in formContent.footer.social_links"
                    :key="index"
                  >
                    <t-input v-model="item.key" placeholder="key" style="width: 120px" />
                    <t-input v-model="item.url" placeholder="URL" />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.footer.social_links, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="
                      addListItem(formContent.footer.social_links, {
                        key: '',
                        url: '',
                      })
                    "
                    >新增社交链接</t-button
                  >
                </div>
              </t-form-item>
              <t-form-item label="栏目与链接">
                <div class="form-list">
                  <div
                    class="form-list-item column-group"
                    v-for="(section, index) in formContent.footer.sections"
                    :key="index"
                  >
                    <t-input v-model="section.title" placeholder="栏目标题" />
                    <div class="nested-list">
                      <div class="form-list-item" v-for="(link, linkIndex) in section.links" :key="linkIndex">
                        <t-input v-model="link.label" placeholder="链接文案" />
                        <t-input v-model="link.url" placeholder="链接地址" />
                        <t-button
                          theme="danger"
                          variant="text"
                          @click="removeListItem(section.links, linkIndex)"
                          >删除</t-button
                        >
                      </div>
                      <t-button
                        theme="default"
                        variant="dashed"
                        @click="addListItem(section.links, { label: '', url: '' })"
                        >新增链接</t-button
                      >
                    </div>
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.footer.sections, index)"
                      >删除栏目</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="
                      addListItem(formContent.footer.sections, {
                        title: '',
                        links: [],
                      })
                    "
                    >新增栏目</t-button
                  >
                </div>
              </t-form-item>
              <t-form-item label="底部徽标">
                <div class="form-list">
                  <div
                    class="form-list-item"
                    v-for="(badge, index) in formContent.footer.badges"
                    :key="index"
                  >
                    <t-input v-model="formContent.footer.badges[index]" />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.footer.badges, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="addListItem(formContent.footer.badges, '')"
                    >新增徽标</t-button
                  >
                </div>
              </t-form-item>
              <t-form-item label="备案信息">
                <div class="form-list">
                  <div
                    class="form-list-item column-group"
                    v-for="(beian, index) in formContent.footer.beian_info"
                    :key="index"
                  >
                    <t-input v-model="beian.number" placeholder="备案号" />
                    <t-input v-model="beian.link_url" placeholder="备案链接" />
                    <t-input v-model="beian.icon_url" placeholder="图标URL（可选）" />
                    <t-button
                      theme="danger"
                      variant="text"
                      @click="removeListItem(formContent.footer.beian_info, index)"
                      >删除</t-button
                    >
                  </div>
                  <t-button
                    theme="default"
                    variant="dashed"
                    @click="
                      addListItem(formContent.footer.beian_info, { number: '', link_url: '', icon_url: '' })
                    "
                    >新增备案信息</t-button
                  >
                </div>
              </t-form-item>
            </template>
            <t-form-item label="自定义HTML" v-if="form.type === 'custom_html'">
              <t-textarea v-model="form.custom_html" :rows="6" />
            </t-form-item>
            <t-row :gutter="16">
              <t-col :xs="12" :sm="4">
                <t-form-item label="语言">
                  <t-select v-model="form.lang">
                    <t-option value="zh-CN" label="简体中文">简体中文</t-option>
                    <t-option value="en-US" label="English">English</t-option>
                  </t-select>
                </t-form-item>
              </t-col>
              <t-col :xs="12" :sm="4">
                <t-form-item label="排序">
                  <t-input-number theme="normal" v-model="form.sort_order" :min="0" style="width: 100%" />
                </t-form-item>
              </t-col>
              <t-col :xs="12" :sm="4">
                <t-form-item label="可见">
                  <t-switch v-model="form.visible" />
                </t-form-item>
              </t-col>
            </t-row>
          </t-form>
        </div>
        <div class="editor-preview">
          <div class="preview-head">
            <strong>实时预览</strong>
            <t-radio-group
              v-model="device"
              theme="button"
              variant="default-filled"
              :options="['自适应', '手机']"
            />
          </div>
          <div class="preview-body">
            <div class="viewport" :class="{ phone: device === '手机' }">
              <BlockSurface :key="form.page + form.type" :content="activeContent" :block="form" preview />
            </div>
          </div>
        </div>
      </div>
    </t-dialog>
  </div>
</template>
<script setup lang="ts">
import { ref, reactive, onMounted, computed, watch } from 'vue';
import { message } from '@/ui/feedback';
import { AddIcon as PlusOutlined } from 'tdesign-icons-vue-next';
import ProTable from '@/components/ProTable.vue';
import BlockSurface from '@/web/BlockSurface.vue';
import { homeFields } from '@/components/portal/cms';
import { banners, shortcuts, products, groups } from '@/web/content';
import { useSiteStore } from '@/stores/site';
const site = useSiteStore();
import { plans, productIds } from '@/web/catalog';
import { faq } from '@/web/records';
const device = ref('自适应');
import { listCmsBlocks, createCmsBlock, updateCmsBlock, deleteCmsBlock } from '@/services/admin';
const loading = ref(false);
const submitting = ref(false);
const modalVisible = ref(false);
const isEditing = ref(false);
const blocks = ref<any[]>([]);
const filters = reactive({ page: '', type: '' });
const pagination = reactive({ current: 1, pageSize: 20, total: 0 });
const form = reactive({
  id: undefined,
  page: 'home',
  type: 'hero',
  title: '',
  subtitle: '',
  content_json: '',
  custom_html: '',
  lang: 'zh-CN',
  visible: true,
  sort_order: 0,
});

watch(
  () => form.page,
  () => {
    if (!typeOptions.value.some((x) => x.value === form.type)) form.type = typeOptions.value[0].value;
  },
);
const structuredTypes = [
  'hero',
  'stats',
  'features',
  'products',
  'cta',
  'posts',
  'resources',
  'calculator',
  'pricing',
  'comparison',
  'footer',
  'help_hero',
  'help_actions',
  'help_faq',
  'help_contact',
];
const formContent = reactive({
  hero: {
    badge: '',
    title1: banners[0].title,
    subtitle: banners[0].text,
    primary_button_text: banners[0].cta,
    primary_button_link: '/console/buy',
    secondary_button_text: '了解详情',
    secondary_button_link: '',
    typewriter_words: [],
    cards: [],
    stats: [],
  },
  stats: { items: [] },
  features: {
    badge: '',
    title: '快捷入口',
    items: shortcuts.map(([title, description, url]) => ({
      title,
      description,
      url: url === 'buy' ? '/console/buy' : url,
    })),
  },
  products: {
    badge: '',
    title: '热门云产品',
    items: products
      .slice(0, 3)
      .map((p) => ({
        tag: p.tag || '',
        title: p.name,
        description: p.text,
        points: [...p.points],
        price: '',
      })),
  },
  cta: {
    title: '开启你的第一台云服务器',
    desc: '',
    button_text: '免费注册',
    button_link: '/register',
    features: [],
  },
  productsHero: {
    badge: '',
    title: '云产品中心',
    subtitle: '从云服务器到网络与镜像，按业务需求选择合适的云资源。',
    features: [],
  },
  productsCalculator: {
    title: '按场景选择配置',
    desc: '',
    scenarios: plans.map((p, plan) => ({ icon: '', name: p.use, recommended: p.name, plan })),
  },
  productsPricing: {
    products: plans.map((p) => ({
      icon: 'cloud',
      name: p.name,
      description: p.desc,
      price: String(p.price),
      recommended: false,
      cta: '立即选购',
      resources: ['CPU', '内存', '存储', '带宽'].map((label, i) => ({
        label,
        value: [p.cpu + ' 核', p.ram + ' GB', p.disk + ' GB', p.band + ' Mbps'][i],
        percent: 0,
      })),
      features: [],
    })),
  },
  productsComparison: { title: '套餐配置对比', rows: [] },
  productsCta: {
    title: '需要选型建议？',
    desc: '',
    contact_text: '联系技术支持',
    contact_link: '/console/tickets',
    email: '',
  },
  docsHero: { title: '', subtitle: '' },
  docsResources: { title: '相关资源', items: [] },
  helpHero: {
    badge: '',
    title_main: '帮助中心',
    title_gradient: '',
    subtitle: '搜索常见问题，或联系技术支持',
    search_placeholder: '搜索常见问题',
    quick_stats: [],
  },
  helpActions: {
    cards: [
      { title: '产品文档', url: '/docs' },
      { title: '入门教程', url: '/tutorials' },
      { title: '提交工单', url: '/console/tickets' },
    ],
  },
  helpFaq: {
    title: '常见问题',
    subtitle: '',
    categories: [...new Set(faq.map((f) => f[0]))].map((label) => ({ key: label, label })),
    faqs: faq.map(([category, question, answer, url]) => ({ category, question, answer, url })),
  },
  helpContact: {
    title: '还有其他问题？',
    description: '',
    channels: [],
    cta_title: '',
    cta_desc: '',
    cta_button_text: '提交工单',
    cta_url: '/console/tickets',
  },
  footer: {
    description: '',
    social_links: [],
    sections: groups.map(([title, items]) => ({
      title: title === '云寻互联' ? site.siteName : title,
      links: items.map(([label, url]) => ({
        label,
        url: typeof url === 'number' ? '/products/' + productIds[url] : url,
      })),
    })),
    badges: [],
    beian_info: [],
  },
});

const isHeroCardList = (cards: any) =>
  Array.isArray(cards) &&
  cards.some((item) => item && (typeof item.title === 'string' || typeof item.desc === 'string'));
const safeParse = (raw: string) => {
  if (!raw) return {};
  try {
    return JSON.parse(raw);
  } catch (error) {
    return {};
  }
};

const resolveHeroStatsFromBlock = (record: any) => {
  if (!record?.content_json) return [];
  const parsed = safeParse(record.content_json || '');
  if (Array.isArray(parsed.items)) return parsed.items;
  if (Array.isArray(parsed.stats)) return parsed.stats;
  return [];
};
const applyContent = (type: string, content: any) => {
  if (!content || typeof content !== 'object') return;
  if (type === 'hero' && form.page === 'products') Object.assign(formContent.productsHero, content);
  if (type === 'hero' && form.page === 'home') {
    const next = homeFields('hero', content);
    if (!isHeroCardList(next.cards)) {
      delete next.cards;
    }
    Object.assign(formContent.hero, next);
  }
  if (type === 'stats' && Array.isArray(content.items)) formContent.stats.items = content.items;
  if (type === 'features') Object.assign(formContent.features, content);
  if (type === 'products') Object.assign(formContent.products, content);
  if (type === 'cta' && form.page === 'products') Object.assign(formContent.productsCta, content);
  if (type === 'cta' && form.page === 'home') Object.assign(formContent.cta, content);
  if (type === 'calculator') Object.assign(formContent.productsCalculator, content);
  if (type === 'pricing') Object.assign(formContent.productsPricing, content);
  if (type === 'comparison') Object.assign(formContent.productsComparison, content);
  if (
    type === 'hero' &&
    (form.page === 'docs' ||
      form.page === 'announcements' ||
      form.page === 'activities' ||
      form.page === 'tutorials')
  )
    Object.assign(formContent.docsHero, content);
  if (type === 'resources') Object.assign(formContent.docsResources, content);
  if (type === 'footer') Object.assign(formContent.footer, content);
  if (type === 'help_hero')
    Object.assign(formContent.helpHero, content, {
      title_main: content.title_main || content.title || formContent.helpHero.title_main,
    });
  if (type === 'help_actions') Object.assign(formContent.helpActions, content);
  if (type === 'help_faq') Object.assign(formContent.helpFaq, content);
  if (type === 'help_contact') Object.assign(formContent.helpContact, content);
};
const buildContentJson = (type: string) => {
  if (type === 'hero' && form.page === 'products') return formContent.productsHero;
  if (
    type === 'hero' &&
    (form.page === 'docs' ||
      form.page === 'announcements' ||
      form.page === 'activities' ||
      form.page === 'tutorials')
  )
    return formContent.docsHero;
  if (type === 'hero') return formContent.hero;
  if (type === 'stats') return formContent.stats;
  if (type === 'features') return formContent.features;
  if (type === 'products') return formContent.products;
  if (type === 'cta' && form.page === 'products') return formContent.productsCta;
  if (type === 'cta') return formContent.cta;
  if (
    type === 'resources' &&
    (form.page === 'docs' ||
      form.page === 'announcements' ||
      form.page === 'activities' ||
      form.page === 'tutorials')
  )
    return formContent.docsResources;
  if (type === 'posts') return {};
  if (type === 'calculator') return formContent.productsCalculator;
  if (type === 'pricing') return formContent.productsPricing;
  if (type === 'comparison') return formContent.productsComparison;
  if (type === 'footer') return formContent.footer;
  if (type === 'help_hero') return formContent.helpHero;
  if (type === 'help_actions') return formContent.helpActions;
  if (type === 'help_faq') return formContent.helpFaq;
  if (type === 'help_contact') return formContent.helpContact;
  return {};
};
const addListItem = (list: any[], value: any) => {
  list.push(value);
};
const removeListItem = (list: any[], index: number) => {
  list.splice(index, 1);
};
const defaultContent = JSON.parse(JSON.stringify(formContent));
const resetContent = () => Object.assign(formContent, structuredClone(defaultContent));
const activeContent = computed(() => buildContentJson(form.type));
const defaultBlocksByPage: Record<string, Record<string, any>> = {
  home: {
    hero: defaultContent.hero,
    features: defaultContent.features,
    products: defaultContent.products,
    cta: defaultContent.cta,
  },
  products: {
    hero: defaultContent.productsHero,
    calculator: defaultContent.productsCalculator,
    pricing: defaultContent.productsPricing,
    comparison: defaultContent.productsComparison,
    cta: defaultContent.productsCta,
  },
  docs: {
    hero: defaultContent.docsHero,
    posts: {},
    resources: defaultContent.docsResources,
  },
  announcements: {
    hero: defaultContent.docsHero,
    posts: {},
    resources: defaultContent.docsResources,
  },
  activities: {
    hero: defaultContent.docsHero,
    posts: {},
    resources: defaultContent.docsResources,
  },
  tutorials: {
    hero: defaultContent.docsHero,
    posts: {},
    resources: defaultContent.docsResources,
  },
  help: {
    help_hero: defaultContent.helpHero,
    help_actions: defaultContent.helpActions,
    help_faq: defaultContent.helpFaq,
    help_contact: defaultContent.helpContact,
  },
  footer: { footer: defaultContent.footer },
};
const typeLabels = {
  hero: '首屏横幅',
  stats: '数据统计',
  features: '特性卡片',
  products: '产品列表',
  cta: '行动横幅',
  posts: '文章列表',
  resources: '相关资源',
  calculator: '配置推荐',
  pricing: '套餐价格',
  comparison: '配置对比',
  footer: '页脚',
  help_hero: '帮助中心横幅',
  help_actions: '快捷入口',
  help_faq: '常见问题',
  help_contact: '联系支持',
  custom_html: '自定义 HTML',
};
const pageLabels = {
  home: '首页',
  docs: '文档',
  announcements: '公告',
  tutorials: '教程',
  activities: '活动',
  help: '帮助中心',
  footer: '页脚',
  products: '产品',
};
const typeOptions = computed(() =>
  [
    ...Object.keys(defaultBlocksByPage[form.page] || {}),
    ...(form.page === 'home' ? ['stats'] : []),
    'custom_html',
  ].map((value) => ({ value, label: typeLabels[value] })),
);
const columns = [
  { title: 'ID', dataIndex: 'id', key: 'id', width: 80 },
  { title: '页面', dataIndex: 'page', key: 'page', width: 100 },
  { title: '类型', dataIndex: 'type', key: 'type', width: 120 },
  { title: '标题', dataIndex: 'title', key: 'title', ellipsis: true },
  { title: '语言', dataIndex: 'lang', key: 'lang', width: 80 },
  { title: '排序', dataIndex: 'sort_order', key: 'sort_order', width: 80 },
  { title: '可见', dataIndex: 'visible', key: 'visible', width: 80 },
  { title: '操作', key: 'actions', width: 150, fixed: 'right' },
];
const fetchBlocks = async () => {
  loading.value = true;
  try {
    // This endpoint returns all matching blocks and has no server pagination or type filter.
    const { data } = await listCmsBlocks(filters.page ? { page: filters.page } : {});
    blocks.value = (data.items || []).filter((item) => !filters.type || item.type === filters.type);
    pagination.total = blocks.value.length;
    pagination.current = Math.min(
      pagination.current,
      Math.max(1, Math.ceil(pagination.total / pagination.pageSize)),
    );
  } finally {
    loading.value = false;
  }
};
const handleTableChange = (pag: any) => {
  pagination.current = pag.current;
  pagination.pageSize = pag.pageSize;
};
const handleFilterChange = () => {
  pagination.current = 1;
  fetchBlocks();
};
const handleToggle = async (record: any, checked: boolean) => {
  try {
    await updateCmsBlock(record.id, { visible: checked });
    record.visible = checked;
    message.success('操作成功');
  } catch (error: any) {
    message.error(error.response?.data?.error || '操作失败');
  }
};
const openCreateModal = () => {
  isEditing.value = false;
  Object.assign(form, {
    id: undefined,
    page: 'home',
    type: 'hero',
    title: '',
    subtitle: '',
    content_json: '',
    custom_html: '',
    lang: 'zh-CN',
    visible: true,
    sort_order: 0,
  });
  resetContent();
  modalVisible.value = true;
};
const openEditModal = (record: any) => {
  isEditing.value = true;
  Object.assign(form, { custom_html: '', subtitle: '' }, record);
  if (structuredTypes.includes(record.type)) {
    resetContent();
    const parsed = safeParse(record.content_json || '');
    applyContent(record.type, parsed);
  }
  if (record.page === 'home' && record.type === 'hero') {
    const statsBlock = blocks.value.find((item) => item?.type === 'stats');
    if (statsBlock) {
      const statsItems = resolveHeroStatsFromBlock(statsBlock);
      if (statsItems.length) {
        formContent.hero.stats = statsItems;
      }
    }
  }
  modalVisible.value = true;
};
const handleSubmit = async () => {
  if (!form.title.trim()) {
    message.error('请填写标题');
    return;
  }
  submitting.value = true;
  try {
    const payload = {
      page: form.page,
      type: form.type,
      title: form.title,
      subtitle: form.subtitle,
      content_json: structuredTypes.includes(form.type)
        ? JSON.stringify(buildContentJson(form.type))
        : form.content_json || '{}',
      custom_html: form.custom_html,
      lang: form.lang,
      visible: form.visible,
      sort_order: form.sort_order,
    };
    if (isEditing.value && form.id) {
      await updateCmsBlock(form.id, payload);
    } else {
      await createCmsBlock(payload);
    }
    message.success(isEditing.value ? '更新成功' : '创建成功');
    modalVisible.value = false;
    fetchBlocks();
  } catch (error: any) {
    message.error(error.response?.data?.error || '操作失败');
  } finally {
    submitting.value = false;
  }
};

const handleDelete = async (record: any) => {
  try {
    await deleteCmsBlock(record.id);
    message.success('删除成功');
    fetchBlocks();
  } catch (error: any) {
    message.error(error.response?.data?.error || '删除失败');
  }
};
onMounted(() => {
  fetchBlocks();
});
</script>
<style scoped>
.cms-blocks-page {
  padding: 24px;
}
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}
.page-title {
  font-size: 20px;
  font-weight: 600;
  margin: 0;
}
.form-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.form-list-item {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  padding: 4px 8px;
  border-radius: 8px;
  border: 1px solid rgba(0, 0, 0, 0.08);
  background: #fff;
}
.form-list-item > :deep(.t-input__wrap),
.form-list-item > :deep(.t-input-number),
.form-list-item > :deep(.t-select__wrap) {
  min-width: 120px;
  flex: 1 1 160px;
}
.form-list-item :deep(.t-button) {
  margin-left: auto;
}
.form-list-item.column-group {
  align-items: flex-start;
  border: 1px solid rgba(0, 0, 0, 0.08);
  border-radius: 12px;
  padding: 12px;
  background: #fafafa;
}
.nested-list {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 8px;
}
.editor-layout {
  display: grid;
  grid-template-columns: minmax(280px, 36%) minmax(0, 1fr);
  height: min(63dvh, 740px);
  gap: 20px;
  min-width: 0;
}
.editor-form {
  overflow: auto;
  overscroll-behavior: contain;
  padding: 0 12px 8px 1px;
  min-width: 0;
}
.editor-form :deep(.t-form__item) {
  margin-bottom: 14px;
}
.editor-form :deep(.t-form__controls-content) > *,
.form-list {
  min-width: 0;
  max-width: 100%;
  width: 100%;
}
.editor-form :deep(.t-form__controls-content) > .t-switch {
  width: auto;
}
.editor-form .form-list-item {
  padding: 12px;
  background: #f7f9fc;
  border-radius: 4px;
}
.editor-preview {
  border: 1px solid #e1e7ef;
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  border-radius: 5px;
  overflow: hidden;
}
.preview-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
  gap: 6px;
  border-bottom: 1px solid #e1e7ef;
  flex-wrap: wrap;
}
.preview-body {
  background: #eff2f7;
  overflow: auto;
  flex: 1;
  min-height: 0;
  padding: 14px;
}
.viewport {
  margin: auto;
  box-shadow: 0 2px 8px #1835600f;
}
.viewport.phone {
  max-width: 375px;
}
@media (max-width: 800px) {
  .editor-layout {
    height: auto;
    display: flex;
    flex-direction: column;
  }
  .editor-form {
    overflow: visible;
    padding: 0 8px;
  }
  .editor-form :deep(input),
  .editor-form :deep(textarea) {
    scroll-margin-top: calc(23dvh + 58px);
  }
  @media (max-height: 600px) {
    .editor-preview {
      position: static !important;
    }
  }
  .editor-preview {
    order: -1;
    position: sticky;
    top: 0;
    z-index: 3;
    background: #fff;
  }
  .preview-head {
    padding: 4px 8px;
  }
  .preview-body {
    flex: auto;
    max-height: 23dvh;
    padding: 6px;
  }
}
</style>
