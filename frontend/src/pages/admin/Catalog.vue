<template>
  <div class="page">
    <div class="page-header">
      <div>
        <div class="page-title">售卖配置<InfoHint label="页面说明" text="地区、线路、套餐与计费策略维护" /></div>
      </div>
      <div class="page-header-actions" style="justify-content: flex-end">
        <t-space>
          <t-select
            v-model="goodsTypeId"
            :options="goodsTypeOptions"
            placeholder="选择商品类型"
            style="width: 260px"
            clearable
          />
          <t-button theme="default" variant="outline" :disabled="!goodsTypeId" @click="openSync(goodsTypeId)">同步当前类型</t-button>
        </t-space>
      </div>
    </div>

    <t-tabs default-value="goods-types">
      <t-tab-panel key="goods-types" value="goods-types" label="商品类型">
        <t-card class="card">
          <div class="page-header-actions" style="justify-content: flex-end; margin-bottom: 12px">
            <t-space>
              <t-button theme="primary" variant="base"  @click="openGoodsType()">新增商品类型</t-button>
            </t-space>
          </div>
          <RecordTable :columns="goodsTypeColumns" :data-source="goodsTypes" row-key="id" :pagination="false">
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'active'">
                <StatusLabel :color="record.active ? 'green' : 'red'">{{ record.active ? '启用' : '停用' }}</StatusLabel>
              </template>
              <template v-else-if="column.key === 'action'">
                <t-space>
                  <t-button theme="primary" variant="base"
                    v-if="isOpenIDCPlugin(record)"
                    size="small"

                    ghost
                    @click="openGoodsTypeManage(record)"
                  >管理</t-button>
                  <t-button theme="default" variant="outline" size="small" @click="openGoodsType(record)">编辑</t-button>
                  <t-button theme="default" variant="outline" size="small" @click="openSync(record.id)">同步</t-button>
                  <t-button theme="danger" variant="outline" size="small"  @click="removeGoodsType(record)">删除</t-button>
                </t-space>
              </template>
            </template>
          </RecordTable>
        </t-card>
      </t-tab-panel>
      <t-tab-panel key="regions" value="regions" label="地区">
        <t-card class="card">
          <div class="page-header-actions" style="justify-content: flex-end; margin-bottom: 12px">
            <t-space>
              <StatusLabel v-if="isCatalogReadonly" color="blue">当前插件声明目录只读：地区由插件同步，不允许手动增删改</StatusLabel>
              <t-button theme="danger" variant="outline" v-if="!isCatalogReadonly"  :disabled="!selectedRegionKeys.length" @click="bulkRemoveRegions">批量删除</t-button>
              <t-button theme="primary" variant="base" v-if="!isCatalogReadonly"  @click="openRegion()">新增地区</t-button>
            </t-space>
          </div>
          <RecordTable
            :columns="regionColumns"
            :data-source="regions"
            row-key="id"
            :pagination="false"
            :row-selection="isCatalogReadonly ? undefined : regionSelection"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'active'">
                <t-switch :label="[' 启用',' 停用']"
                  :value="!!record.active"
                  :loading="!!regionActiveBusy[record.id]"


                  @change="(v) => toggleRegionActive(record, v as boolean)"
                />
              </template>
              <template v-else-if="column.key === 'action'">
                <t-space>
                  <t-button theme="default" variant="outline" v-if="!isCatalogReadonly" size="small" @click="openRegion(record)">编辑</t-button>
                  <t-button theme="danger" variant="outline" v-if="!isCatalogReadonly" size="small"  @click="removeRegion(record)">删除</t-button>
                </t-space>
              </template>
            </template>
          </RecordTable>
        </t-card>
      </t-tab-panel>

      <t-tab-panel key="lines" value="lines" label="线路/附加项">
        <t-card class="card">
          <div class="page-header-actions" style="justify-content: flex-end; margin-bottom: 12px">
            <t-space>
              <StatusLabel v-if="isCatalogReadonly" color="blue">当前插件声明目录只读：线路由插件同步，仅允许启用/禁用</StatusLabel>
              <t-button theme="danger" variant="outline" v-if="!isCatalogReadonly"  :disabled="!selectedLineKeys.length" @click="bulkRemoveLines">批量删除</t-button>
              <t-button theme="primary" variant="base" v-if="!isCatalogReadonly"  @click="openLine()">新增线路</t-button>
            </t-space>
          </div>
          <RecordTable
            :columns="lineColumns"
            :data-source="lines"
            row-key="id"
            :pagination="false"
            :row-selection="isCatalogReadonly ? undefined : lineSelection"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'region_id'">
                {{ regionNameById(record.region_id) }}
              </template>
              <template v-else-if="column.key === 'active'">
                <t-switch :label="[' 启用',' 停用']"
                  :value="!!record.active"
                  :loading="!!lineActiveBusy[record.id]"


                  @change="(v) => toggleLineActiveSwitch(record, v as boolean)"
                />
              </template>
              <template v-else-if="column.key === 'visible'">
                <StatusLabel :color="record.visible ? 'green' : 'default'">{{ record.visible ? '可见' : '隐藏' }}</StatusLabel>
              </template>
              <template v-else-if="column.key === 'capacity_remaining'">
                <StatusLabel :color="capacityTagColor(record.capacity_remaining)">{{ formatCapacity(record.capacity_remaining) }}</StatusLabel>
              </template>
              <template v-else-if="column.key === 'action'">
                <t-space wrap>
                  <t-button theme="primary" variant="base"
                    v-if="canOpenHostAgent"
                    size="small"

                    ghost
                    @click="openLineVMs(record)"
                  >管理虚拟机</t-button>
                  <t-button theme="default" variant="outline"
                    v-if="canOpenHostAgent"
                    size="small"
                    @click="openLineHost(record)"
                  >编辑主机</t-button>
                  <template v-if="!isCatalogReadonly">
                    <t-button theme="default" variant="outline" size="small" @click="openLine(record)">编辑</t-button>
                    <t-button theme="danger" variant="outline" size="small"  @click="removeLine(record)">删除</t-button>
                  </template>
                </t-space>
              </template>
            </template>
          </RecordTable>
        </t-card>
      </t-tab-panel>

      <t-tab-panel key="packages" value="packages" label="套餐">
        <t-card class="card">
          <div class="page-header-actions" style="justify-content: space-between; margin-bottom: 12px">
            <t-space>
              <t-select v-model="packageLineId" clearable placeholder="筛选线路" style="width: 200px">
                <t-option label="全部线路" value="all">全部线路</t-option>
                <t-option :label="String(line.name)" v-for="line in lines" :key="line.id" :value="line.id">
                  {{ line.name }}
                </t-option>
              </t-select>
            </t-space>
            <t-space>
              <t-button theme="danger" variant="outline"  :disabled="!selectedPackageKeys.length" @click="bulkRemovePackages">批量删除</t-button>
              <t-button theme="default" variant="outline" @click="openBatch">批量生成</t-button>
              <t-button theme="primary" variant="base"  @click="openPackage()">新增套餐</t-button>
            </t-space>
          </div>
          <RecordTable
            :columns="packageColumns"
            :data-source="filteredPackages"
            row-key="id"
            :pagination="false"
            :row-selection="packageSelection"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'plan_group_id'">
                {{ lineNameById(record.plan_group_id) }}
              </template>
              <template v-else-if="column.key === 'monthly_price'">
                <div>{{ Number(record.monthly_price).toFixed(2) }}</div>
                <small v-if="record.integration_package_id" class="subtle">
                  {{ priceModeLabel(record.price_sync) }}{{ isAutoPrice(record.price_sync) ? ' · ' + record.price_percent + '%' : '' }}
                </small>
              </template>
              <template v-else-if="column.key === 'active'">
                <StatusLabel :color="record.active ? 'green' : 'red'">{{ record.active ? '启用' : '停用' }}</StatusLabel>
              </template>
              <template v-else-if="column.key === 'visible'">
                <StatusLabel :color="record.visible ? 'green' : 'default'">{{ record.visible ? '可见' : '隐藏' }}</StatusLabel>
              </template>
              <template v-else-if="column.key === 'capacity_remaining'">
                <StatusLabel :color="capacityTagColor(record.capacity_remaining)">{{ formatCapacity(record.capacity_remaining) }}</StatusLabel>
              </template>
              <template v-else-if="column.key === 'action'">
                <t-space>
                  <t-button theme="default" variant="outline" size="small" @click="openPackage(record)">编辑</t-button>
                  <t-button theme="danger" variant="outline" size="small"  @click="removePackage(record)">删除</t-button>
                </t-space>
              </template>
            </template>
          </RecordTable>
        </t-card>
      </t-tab-panel>

      <t-tab-panel key="images" value="images" label="系统镜像">
        <t-card class="card">
          <div class="page-header-actions" style="justify-content: space-between; margin-bottom: 12px">
            <t-space>
              <t-select v-model="imageLineId" clearable placeholder="选择同步线路" style="width: 200px">
                <t-option :label="String(`${line.name} (${lineImageCountByLineId(line.id)})`)" v-for="line in lines" :key="line.id" :value="line.id">
                  {{ `${line.name} (${lineImageCountByLineId(line.id)})` }}
                </t-option>
              </t-select>
              <span class="subtle">同步会更新线路可用镜像</span>
            </t-space>
            <t-space>
              <t-button theme="danger" variant="outline"  :disabled="!selectedImageKeys.length" @click="bulkRemoveImages">批量删除</t-button>
              <t-button theme="default" variant="outline" @click="syncImages">同步镜像</t-button>
              <t-button theme="primary" variant="base"  @click="openImage()">新增镜像</t-button>
            </t-space>
          </div>
          <RecordTable
            :columns="imageColumns"
            :data-source="filteredImages"
            row-key="id"
            :pagination="false"
            :row-selection="imageSelection"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'type'">
                <StatusLabel :color="typeTagColor(record.type)">
                  <WindowsOutlined v-if="isWindowsType(record.type)" />
                  <CodeOutlined v-else-if="isLinuxType(record.type)" />
                  <span style="margin-left: 6px">{{ formatImageType(record.type) }}</span>
                </StatusLabel>
              </template>
              <template v-else-if="column.key === 'lines'">
                <template v-if="record.line_names && record.line_names.length">
                  <StatusLabel v-for="ln in record.line_names" :key="ln" color="blue">{{ ln }}</StatusLabel>
                </template>
                <span v-else class="subtle">—</span>
              </template>
              <template v-else-if="column.key === 'enabled'">
                <t-switch :label="[' 启用',' 停用']"
                  :value="!!record.enabled"
                  :loading="!!imageEnabledBusy[record.id]"


                  @change="(v) => toggleImageEnabled(record, v as boolean)"
                />
              </template>
              <template v-else-if="column.key === 'action'">
                <t-space>
                  <t-button theme="default" variant="outline" size="small" @click="openImage(record)">编辑</t-button>
                  <t-button theme="danger" variant="outline" size="small"  @click="removeImage(record)">删除</t-button>
                </t-space>
              </template>
            </template>
          </RecordTable>
        </t-card>
      </t-tab-panel>

      <t-tab-panel key="billing" value="billing" label="计费周期">
        <t-card class="card">
          <div class="page-header-actions" style="justify-content: flex-end; margin-bottom: 12px">
            <t-space>
              <t-button theme="danger" variant="outline"  :disabled="!selectedCycleKeys.length" @click="bulkRemoveCycles">批量删除</t-button>
              <t-button theme="primary" variant="base"  @click="openCycle()">新增周期</t-button>
            </t-space>
          </div>
          <RecordTable
            :columns="cycleColumns"
            :data-source="billingCycles"
            row-key="id"
            :pagination="false"
            :row-selection="cycleSelection"
          >
            <template #bodyCell="{ column, record }">
              <template v-if="column.key === 'action'">
                <t-space>
                  <t-button theme="default" variant="outline" size="small" @click="openCycle(record)">编辑</t-button>
                  <t-button theme="danger" variant="outline" size="small"  @click="removeCycle(record)">删除</t-button>
                </t-space>
              </template>
            </template>
          </RecordTable>
        </t-card>
      </t-tab-panel>
    </t-tabs>

    <t-dialog
      v-model:visible="syncOpen"
      :header="`同步售卖目录 · ${syncTarget?.name || ''}`"
      width="min(480px, 94vw)"
      :close-on-overlay-click="false"
      :close-on-esc-keydown="!syncBusy"
      :close-btn="!syncBusy"
      :cancel-btn="{ disabled: syncBusy }"
      :confirm-btn="{ content: '开始同步', disabled: !syncScopes.length || syncBusy, loading: syncBusy }"
      @confirm="submitSync"
    >
      <t-checkbox-group v-model="syncScopes" class="catalog-scopes" :disabled="syncBusy">
        <t-checkbox v-for="item in scopeOptions" :key="item.value" :value="item.value">
          {{ item.label }}
          <span class="scope-note">{{ item.note }}</span>
        </t-checkbox>
      </t-checkbox-group>
      <t-alert v-if="syncScopes.includes('products')" theme="info" message="仅新增正价套餐。零价和无有效报价的商品会跳过，已有套餐的配置和售价保持不变。" />
      <t-alert v-if="!syncScopes.includes('lines') && (syncScopes.includes('images') || syncScopes.includes('products'))" theme="info" message="仅处理已关联的线路。要导入新线路，请同时选择地区和线路。" />
    </t-dialog>

    <t-dialog v-model:visible="goodsTypeOpen" header="商品类型" width="min(600px, 96vw)" :confirm-btn="{ disabled: automationConfigLoading || pendingConfirmation || financeConfigUnavailable, loading: goodsTypeSaving }" @confirm="submitGoodsType">
      <t-form :data="goodsTypeForm" reset-type="initial" label-align="top">
        <t-form-item name="name" label="名称"><t-input v-model="goodsTypeForm.name" /></t-form-item>
        <t-form-item name="code" label="代码"><t-input v-model="goodsTypeForm.code" /></t-form-item>
        <t-form-item name="sort_order" label="排序"><t-input-number v-model="goodsTypeForm.sort_order" :min="0" style="width: 100%" /></t-form-item>
        <t-form-item label="自动化实例">
          <t-select
            :value="selectedAutomationRef"
            @change="changeAutomation"
            :options="automationOptions"
            :loading="automationLoading"
            placeholder="选择 automation 插件实例"
            filterable

            clearable
          />
        </t-form-item>
        <t-card v-if="goodsTypeForm.automation_plugin_id && goodsTypeForm.automation_instance_id" size="small" title="自动化实例配置">
          <t-loading :loading="automationConfigLoading">
            <NoticeBox v-if="optionsUnavailable" theme="warning" title="未能获取上游选项，可手动填写或稍后重试。" />
            <NoticeBox v-if="automationConfigError" theme="error" :title="automationConfigError"  style="margin-bottom: 10px" />
            <JsonSchemaForm
              v-if="automationConfigSchema"
              v-model:modelValue="automationConfigModel"
              :schema="automationConfigSchema"
              :uiSchema="automationConfigUI"
            />
          </t-loading>
        </t-card>
        <t-row :gutter="12">
          <t-col :span="6"><t-form-item name="resize_enabled" label="允许升降配"><t-switch v-model="goodsTypeForm.resize_enabled" /></t-form-item></t-col>
          <t-col :span="6"><t-form-item name="refund_enabled" label="允许退款"><t-switch :value="!financeRefundLocked && goodsTypeForm.refund_enabled" :disabled="financeRefundLocked" @change="(v: boolean) => goodsTypeForm.refund_enabled = v" /></t-form-item></t-col>
        </t-row>
        <t-form-item name="active" label="启用"><t-switch v-model="goodsTypeForm.active" /></t-form-item>
      </t-form>
    </t-dialog>

    <t-drawer :close-btn="true" :footer="false" v-model:visible="regionOpen" header="地区" size="420px" @close="resetRegion">
      <t-form :data="regionForm" reset-type="initial" label-align="top">
        <t-form-item name="name" label="名称"><t-input v-model="regionForm.name" /></t-form-item>
        <t-form-item name="code" label="代码"><t-input v-model="regionForm.code" /></t-form-item>
        <t-form-item name="active" label="启用"><t-switch v-model="regionForm.active" /></t-form-item>
        <t-space>
          <t-button theme="primary" variant="base"  @click="submitRegion">保存</t-button>
          <t-button theme="default" variant="outline" @click="regionOpen = false">取消</t-button>
        </t-space>
      </t-form>
    </t-drawer>

    <t-drawer :close-btn="true" :footer="false" v-model:visible="lineOpen" header="线路" size="520px" @close="resetLine">
      <t-form :data="lineForm" reset-type="initial" label-align="top">
        <t-form-item label="地区"><t-select v-model="lineForm.region_id">
            <t-option :label="String(region.name)" v-for="region in regions" :key="region.id" :value="region.id">{{ region.name }}</t-option>
          </t-select></t-form-item>
        <t-form-item name="name" label="线路名称"><t-input v-model="lineForm.name" /></t-form-item>
        <t-form-item name="line_id" label="云线路 ID"><t-input v-model="lineForm.line_id" /></t-form-item>
        <t-row :gutter="12">
          <t-col :span="6"><t-form-item name="unit_core" label="CPU 单价"><t-input-number v-model="lineForm.unit_core" :min="0" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="6"><t-form-item name="unit_mem" label="内存单价"><t-input-number v-model="lineForm.unit_mem" :min="0" style="width: 100%" /></t-form-item></t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="6"><t-form-item name="unit_disk" label="磁盘单价"><t-input-number v-model="lineForm.unit_disk" :min="0" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="6"><t-form-item name="unit_bw" label="带宽单价"><t-input-number v-model="lineForm.unit_bw" :min="0" style="width: 100%" /></t-form-item></t-col>
        </t-row>
        <t-divider />
        <div class="section-title">附加项范围</div>
        <div class="subtle" style="margin-bottom: 8px">规则：-1 表示禁用该附加项，0 表示不限制上限/下限。</div>
        <t-row :gutter="12">
          <t-col :span="4"><t-form-item name="add_core_min" label="CPU最小"><t-input-number v-model="lineForm.add_core_min" :min="-1" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="add_core_max" label="CPU最大"><t-input-number v-model="lineForm.add_core_max" :min="0" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="add_core_step" label="CPU步进"><t-input-number v-model="lineForm.add_core_step" :min="1" style="width: 100%" /></t-form-item></t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="4"><t-form-item name="add_mem_min" label="内存最小"><t-input-number v-model="lineForm.add_mem_min" :min="-1" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="add_mem_max" label="内存最大"><t-input-number v-model="lineForm.add_mem_max" :min="0" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="add_mem_step" label="内存步进"><t-input-number v-model="lineForm.add_mem_step" :min="1" style="width: 100%" /></t-form-item></t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="4"><t-form-item name="add_disk_min" label="磁盘最小"><t-input-number v-model="lineForm.add_disk_min" :min="-1" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="add_disk_max" label="磁盘最大"><t-input-number v-model="lineForm.add_disk_max" :min="0" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="add_disk_step" label="磁盘步进"><t-input-number v-model="lineForm.add_disk_step" :min="1" style="width: 100%" /></t-form-item></t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="4"><t-form-item name="add_bw_min" label="带宽最小"><t-input-number v-model="lineForm.add_bw_min" :min="-1" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="add_bw_max" label="带宽最大"><t-input-number v-model="lineForm.add_bw_max" :min="0" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="add_bw_step" label="带宽步进"><t-input-number v-model="lineForm.add_bw_step" :min="1" style="width: 100%" /></t-form-item></t-col>
        </t-row>
        <t-form-item name="active" label="启用"><t-switch v-model="lineForm.active" /></t-form-item>
        <t-form-item name="visible" label="可见"><t-switch v-model="lineForm.visible" /></t-form-item>
        <t-form-item name="capacity_remaining" label="余量" help="负数表示不限，0 表示售罄">
          <t-input-number v-model="lineForm.capacity_remaining" :min="-1" style="width: 100%" />
        </t-form-item>
        <t-form-item label="可用镜像">
          <t-select v-model="lineForm.image_ids" multiple placeholder="选择该线路可用镜像">
            <t-option :label="img.name" v-for="img in systemImages" :key="img.id" :value="img.id">
              {{ img.name }} ({{ img.type || "-" }})
            </t-option>
          </t-select>
          <div class="subtle" style="margin-top: 6px">同步会更新该线路可用镜像</div>
        </t-form-item>
        <t-space>
          <t-button theme="primary" variant="base"  @click="submitLine">保存</t-button>
          <t-button theme="default" variant="outline" @click="lineOpen = false">取消</t-button>
        </t-space>
      </t-form>
    </t-drawer>

    <t-drawer :close-btn="true" :footer="false" v-model:visible="packageOpen" header="套餐" size="536px" destroy-on-close @close="resetPackage">
      <t-form ref="packageFormRef" :data="packageForm" :rules="packageRules" reset-type="initial" label-align="top">
        <t-form-item name="name" label="名称"><t-input v-model="packageForm.name" /></t-form-item>
        <t-form-item name="plan_group_id" label="线路">
          <t-select v-model="packageForm.plan_group_id" placeholder="选择线路">
            <t-option :label="String(line.name)" v-for="line in lines" :key="line.id" :value="line.id">
              {{ line.name }}
            </t-option>
          </t-select>
        </t-form-item>
        <t-row :gutter="12">
          <t-col :span="6"><t-form-item name="cores" label="CPU"><t-input-number v-model="packageForm.cores" :min="1" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="6"><t-form-item name="memory_gb" label="内存(GB)"><t-input-number v-model="packageForm.memory_gb" :min="1" style="width: 100%" /></t-form-item></t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="6"><t-form-item name="disk_gb" label="磁盘(GB)"><t-input-number v-model="packageForm.disk_gb" :min="10" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="6"><t-form-item name="bandwidth_mbps" label="带宽(Mbps)"><t-input-number v-model="packageForm.bandwidth_mbps" :min="1" style="width: 100%" /></t-form-item></t-col>
        </t-row>
        <div class="subtle" style="margin-bottom: 16px">实践建议：套餐磁盘大小尽量统一，可降低升降配中的容量兼容问题。</div>
        <t-row :gutter="12">
          <t-col :span="6"><t-form-item name="cpu_model" label="CPU 型号"><t-input v-model="packageForm.cpu_model" /></t-form-item></t-col>
          <t-col :span="6"><t-form-item name="port_num" label="端口数"><t-input-number v-model="packageForm.port_num" :min="0" style="width: 100%" /></t-form-item></t-col>
        </t-row>
        <template v-if="packageForm.integration_package_id">
          <t-form-item v-if="quotaSummary" label="上游套餐配额">
            <span>{{ quotaSummary }}</span>
          </t-form-item>
          <t-form-item name="price_sync" label="月费定价" :help="priceHelp">
            <t-select v-model="packageForm.price_sync" :options="priceModes" />
          </t-form-item>
          <t-form-item v-if="isAutoPrice(packageForm.price_sync)" name="price_percent" label="报价比例 (%)">
            <t-input-number v-model="packageForm.price_percent" :min="1" :max="10000" :decimal-places="0" style="width: 100%" />
          </t-form-item>
        </template>
        <t-form-item name="monthly_price" :label="isAutoPrice(packageForm.price_sync) ? '当前月费' : '月费'">
          <t-input-number v-model="packageForm.monthly_price" :min="0" :decimal-places="2"
            :disabled="isAutoPrice(packageForm.price_sync)" style="width: 100%"
            @change="onMonthlyEdit" />
        </t-form-item>
        <t-form-item name="active" label="启用"><t-switch v-model="packageForm.active" /></t-form-item>
        <t-form-item name="visible" label="可见"><t-switch v-model="packageForm.visible" /></t-form-item>
        <t-form-item name="capacity_remaining" label="余量" help="负数表示不限，0 表示售罄">
          <t-input-number v-model="packageForm.capacity_remaining" :min="-1" style="width: 100%" />
        </t-form-item>
        <t-space>
          <t-button theme="primary" variant="base"  :loading="packageSaving" @click="submitPackage">保存</t-button>
          <t-button theme="default" variant="outline" @click="packageOpen = false">取消</t-button>
        </t-space>
      </t-form>
    </t-drawer>

    <t-drawer :close-btn="true" :footer="false" v-model:visible="imageOpen" header="系统镜像" size="420px" @close="resetImage">
      <t-form :data="imageForm" reset-type="initial" label-align="top">
        <t-form-item name="image_id" label="镜像 ID">
          <t-input-number v-model="imageForm.image_id" :min="1" :decimal-places="0" style="width: 100%" />
        </t-form-item>
        <t-form-item name="name" label="名称"><t-input v-model="imageForm.name" /></t-form-item>
        <t-form-item name="type" label="类型">
          <t-select v-model="imageForm.type" :options="IMAGE_TYPE_OPTIONS" placeholder="请选择镜像类型" />
        </t-form-item>
        <t-form-item name="enabled" label="启用"><t-switch v-model="imageForm.enabled" /></t-form-item>
        <t-space>
          <t-button theme="primary" variant="base"  @click="submitImage">保存</t-button>
          <t-button theme="default" variant="outline" @click="imageOpen = false">取消</t-button>
        </t-space>
      </t-form>
    </t-drawer>

    <t-drawer :close-btn="true" :footer="false" v-model:visible="cycleOpen" header="计费周期" size="420px" @close="resetCycle">
      <t-form :data="cycleForm" reset-type="initial" label-align="top">
        <t-form-item name="name" label="名称"><t-input v-model="cycleForm.name" /></t-form-item>
        <t-form-item name="months" label="月数"><t-input-number v-model="cycleForm.months" :min="1" style="width: 100%" /></t-form-item>
        <t-form-item name="multiplier" label="倍率"><t-input-number v-model="cycleForm.multiplier" :min="0" style="width: 100%" /></t-form-item>
        <t-row :gutter="12">
          <t-col :span="6"><t-form-item name="min_qty" label="最小数量"><t-input-number v-model="cycleForm.min_qty" :min="1" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="6"><t-form-item name="max_qty" label="最大数量"><t-input-number v-model="cycleForm.max_qty" :min="1" style="width: 100%" /></t-form-item></t-col>
        </t-row>
        <t-form-item name="active" label="启用"><t-switch v-model="cycleForm.active" /></t-form-item>
        <t-space>
          <t-button theme="primary" variant="base"  @click="submitCycle">保存</t-button>
          <t-button theme="default" variant="outline" @click="cycleOpen = false">取消</t-button>
        </t-space>
      </t-form>
    </t-drawer>

    <t-dialog v-model:visible="batchOpen" header="批量生成套餐" width="920px" :footer="false" @close="closeBatch">
      <t-form :data="batchForm" reset-type="initial" label-align="top">
        <t-divider>基础配置</t-divider>
        <t-row :gutter="12">
          <t-col :span="4">
            <t-form-item label="线路">
              <t-select v-model="batchForm.plan_group_id" placeholder="选择线路">
                <t-option :label="String(line.name)" v-for="line in lines" :key="line.id" :value="line.id">
                  {{ line.name }}
                </t-option>
              </t-select>
            </t-form-item>
          </t-col>
          <t-col :span="4">
            <t-form-item name="price_multiplier" label="定价倍率">
              <t-input-number v-model="batchForm.price_multiplier" :min="0.1" :step="0.1" style="width: 100%" />
            </t-form-item>
          </t-col>
          <t-col :span="4">
            <t-form-item name="port_num" label="端口数">
              <t-input-number v-model="batchForm.port_num" :min="0" style="width: 100%" />
            </t-form-item>
          </t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="3">
            <t-form-item name="total_cost" label="线路总成本">
              <t-input-number v-model="batchForm.total_cost" :min="0" style="width: 100%" />
            </t-form-item>
          </t-col>
          <t-col :span="3"><t-form-item name="cpu_model" label="CPU 型号"><t-input v-model="batchForm.cpu_model" /></t-form-item></t-col>
          <t-col :span="3"><t-form-item name="active" label="启用"><t-switch v-model="batchForm.active" /></t-form-item></t-col>
          <t-col :span="3"><t-form-item name="visible" label="可见"><t-switch v-model="batchForm.visible" /></t-form-item></t-col>
        </t-row>
        <t-divider>资源规则</t-divider>
        <t-row :gutter="12">
          <t-col :span="4"><t-form-item name="cpu_min" label="CPU 最小"><t-input-number v-model="batchForm.cpu_min" :min="1" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="cpu_max" label="CPU 最大"><t-input-number v-model="batchForm.cpu_max" :min="1" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="cpu_step" label="CPU 步进"><t-input-number v-model="batchForm.cpu_step" :min="1" style="width: 100%" /></t-form-item></t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="4"><t-form-item name="memory_ratio" label="内存比率(GB/核)"><t-input-number v-model="batchForm.memory_ratio" :min="0.5" :step="0.5" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="memory_min" label="内存最小"><t-input-number v-model="batchForm.memory_min" :min="1" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="memory_max" label="内存最大"><t-input-number v-model="batchForm.memory_max" :min="1" style="width: 100%" /></t-form-item></t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="4"><t-form-item name="disk_min" label="存储最小(GB)"><t-input-number v-model="batchForm.disk_min" :min="1" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="disk_max" label="存储最大(GB)"><t-input-number v-model="batchForm.disk_max" :min="1" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="disk_step" label="存储步进(GB)"><t-input-number v-model="batchForm.disk_step" :min="1" style="width: 100%" /></t-form-item></t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="4"><t-form-item name="bw_min" label="带宽最小(Mbps)"><t-input-number v-model="batchForm.bw_min" :min="1" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="bw_max" label="带宽最大(Mbps)"><t-input-number v-model="batchForm.bw_max" :min="1" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="bw_step" label="带宽步进(Mbps)"><t-input-number v-model="batchForm.bw_step" :min="1" style="width: 100%" /></t-form-item></t-col>
        </t-row>

        <t-divider>容量计算</t-divider>
        <t-row :gutter="12">
          <t-col :span="3"><t-form-item name="total_cores" label="CPU 总量"><t-input-number v-model="batchForm.total_cores" :min="0" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="3"><t-form-item name="total_mem" label="内存总量(GB)"><t-input-number v-model="batchForm.total_mem" :min="0" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="3"><t-form-item name="total_disk" label="存储总量(GB)"><t-input-number v-model="batchForm.total_disk" :min="0" style="width: 100%" /></t-form-item></t-col>
          <t-col :span="3"><t-form-item name="total_bw" label="带宽总量(Mbps)"><t-input-number v-model="batchForm.total_bw" :min="0" style="width: 100%" /></t-form-item></t-col>
        </t-row>
        <t-row :gutter="12">
          <t-col :span="4"><t-form-item name="overcommit_enabled" label="是否超开"><t-switch v-model="batchForm.overcommit_enabled" /></t-form-item></t-col>
          <t-col :span="4"><t-form-item name="overcommit_ratio" label="超开倍率"><t-input-number v-model="batchForm.overcommit_ratio" :min="1" :step="0.1" style="width: 100%" :disabled="!batchForm.overcommit_enabled" /></t-form-item></t-col>
          <t-col :span="4">
            <div class="subtle" style="margin-top: 30px">用于计算余量，留空表示不限制</div>
          </t-col>
        </t-row>

        <t-space style="margin-bottom: 16px">
          <t-button theme="primary" variant="base"  @click="generatePackages">生成套餐</t-button>
          <t-button theme="default" variant="outline" @click="clearGenerated">清空预览</t-button>
        </t-space>

        <RecordTable :columns="batchColumns" :data-source="generatedPackages" row-key="key" :pagination="false" size="small">
          <template #bodyCell="{ column, record }">
            <template v-if="column.key === 'capacity_remaining'">
              {{ formatCapacity(record.capacity_remaining) }}
            </template>
          </template>
        </RecordTable>

        <div style="margin-top: 16px; text-align: right">
          <t-space>
            <t-button theme="primary" variant="base" :disabled="!generatedPackages.length"  @click="applyGenerated">应用生成</t-button>
            <t-button theme="default" variant="outline" @click="closeBatch">关闭</t-button>
          </t-space>
        </div>
      </t-form>
    </t-dialog>
  </div>
</template>

<script setup lang="ts">
import { clearConfirmations, confirmationPending, connectorDefaults, needsCatalogOptions, parseConfigTemplates, productSelectorOptions } from "@/utils/automationOptions";
import InfoHint from '@/components/InfoHint.vue';
import { computed, onMounted, reactive, ref, watch } from "vue";
import { CodeIcon as CodeOutlined, LogoWindowsIcon as WindowsOutlined } from "tdesign-icons-vue-next";
import JsonSchemaForm from "@/components/forms/JsonSchemaForm.vue";
import {
  listRegions,
  createRegion,
  updateRegion,
  deleteRegion,
  bulkDeleteRegions,
  listLines,
  createLine,
  updateLine,
  deleteLine,
  bulkDeleteLines,
  listPackages,
  createPackage,
  updatePackage,
  deletePackage,
  bulkDeletePackages,
  listSystemImages,
  createSystemImage,
  updateSystemImage,
  deleteSystemImage,
  bulkDeleteSystemImages,
  setLineSystemImages,
  syncSystemImages,
  listBillingCycles,
  createBillingCycle,
  updateBillingCycle,
  deleteBillingCycle,
  bulkDeleteBillingCycles,
  listGoodsTypes,
  type CatalogScope,
  syncGoodsTypeAutomation,
  setRegionActive,
  getGoodsTypeAutomationOptions,
  getGoodsTypeCapabilities,
  updateGoodsTypeCapabilities,
  createGoodsType,
  updateGoodsType,
  deleteGoodsType,
  listAdminPlugins,
  getAdminPluginInstanceConfigSchema,
  getAdminPluginInstanceConfig,
  updateAdminPluginInstanceConfig
} from "@/services/admin";
import { message, Modal } from "@/ui/feedback";

const regions = ref([]);
const lines = ref([]);
const packages = ref([]);
const systemImages = ref([]);
const billingCycles = ref([]);

const goodsTypes = ref<any[]>([]);
const automationPlugins = ref<any[]>([]);
const goodsTypeId = ref<any>(null);
const goodsTypeOptions = computed(() =>
  (goodsTypes.value || [])
    .filter((gt) => gt.active !== false)
    .sort((a, b) => {
      const sa = Number(a.sort_order ?? 0);
      const sb = Number(b.sort_order ?? 0);
      if (sa !== sb) return sa - sb;
      return Number(a.id ?? 0) - Number(b.id ?? 0);
    })
    .map((gt) => ({ label: gt.name, value: gt.id }))
);

const toAutomationRef = (pluginID: any, instanceID: any) => {
  const plugin = String(pluginID || "").trim();
  const instance = String(instanceID || "default").trim() || "default";
  if (!plugin) return "";
  return `${plugin}:${instance}`;
};

const selectedGoodsType = computed(() => {
  if (!goodsTypeId.value) return null;
  return goodsTypes.value.find((item) => Number(item.id) === Number(goodsTypeId.value)) || null;
});

const isCatalogReadonly = computed(() => {
  const current = selectedGoodsType.value;
  if (!current) return false;
  const targetRef = toAutomationRef(current.automation_plugin_id, current.automation_instance_id);
  if (!targetRef) return false;
  const plugin = automationPlugins.value.find(
    (item) => toAutomationRef(item?.plugin_id, item?.instance_id) === targetRef
  );
  return !!plugin?.manifest?.capabilities?.automation?.catalog_readonly;
});

const goodsTypeColumns = [
  { title: "ID", dataIndex: "id", key: "id" },
  { title: "名称", dataIndex: "name", key: "name" },
  { title: "代码", dataIndex: "code", key: "code" },
  { title: "自动化插件", dataIndex: "automation_plugin_id", key: "automation_plugin_id" },
  { title: "插件实例", dataIndex: "automation_instance_id", key: "automation_instance_id" },
  { title: "排序", dataIndex: "sort_order", key: "sort_order" },
  { title: "启用", dataIndex: "active", key: "active" },
  { title: "操作", key: "action", width: 256 }
];

const selectedRegionKeys = ref([]);
const selectedLineKeys = ref([]);
const selectedPackageKeys = ref([]);
const selectedImageKeys = ref([]);
const selectedCycleKeys = ref([]);

const packageLineId = ref(null);
const imageLineId = ref(null);
const lineScopedImages = ref([]);
const lineImageCountMap = ref<Record<number, number>>({});
const batchOpen = ref(false);
const generatedPackages = ref([]);

const filteredPackages = computed(() => {
  if (!packageLineId.value || packageLineId.value === "all") return packages.value;
  const target = Number(packageLineId.value);
  return packages.value.filter((item) => Number(item.plan_group_id) === target);
});

const filteredImages = computed(() => {
  if (!imageLineId.value) return systemImages.value;
  return lineScopedImages.value;
});

const regionSelection = computed(() => ({
  selectedRowKeys: selectedRegionKeys.value,
  onChange: (keys) => {
    selectedRegionKeys.value = keys;
  }
}));
const lineSelection = computed(() => ({
  selectedRowKeys: selectedLineKeys.value,
  onChange: (keys) => {
    selectedLineKeys.value = keys;
  }
}));
const packageSelection = computed(() => ({
  selectedRowKeys: selectedPackageKeys.value,
  onChange: (keys) => {
    selectedPackageKeys.value = keys;
  }
}));
const imageSelection = computed(() => ({
  selectedRowKeys: selectedImageKeys.value,
  onChange: (keys) => {
    selectedImageKeys.value = keys;
  }
}));
const cycleSelection = computed(() => ({
  selectedRowKeys: selectedCycleKeys.value,
  onChange: (keys) => {
    selectedCycleKeys.value = keys;
  }
}));

const regionOpen = ref(false);
const lineOpen = ref(false);
const packageOpen = ref(false);
const imageOpen = ref(false);
const cycleOpen = ref(false);

const goodsTypeOpen = ref(false);
const goodsTypeSaving = ref(false);
const pendingConfirmation = computed(() => confirmationPending(automationConfigSchema.value?.properties, automationConfigModel.value));
const financeConfigUnavailable = computed(() => goodsTypeForm.automation_plugin_id === "mofang_openapi" && !!automationConfigError.value);
const financeRefundLocked = computed(() => goodsTypeForm.automation_plugin_id === "mofang_openapi" &&
  (automationConfigModel.value.force_enable_refund !== true || pendingConfirmation.value));
const automationLoading = ref(false);
const automationOptions = ref<{ label: string; value: string }[]>([]);
const selectedAutomationRef = computed(() => toAutomationRef(goodsTypeForm.automation_plugin_id, goodsTypeForm.automation_instance_id));
let configRequest = 0;
let initialConfig = "";
const optionsUnavailable = ref(false);
const automationConfigLoading = ref(false);
const automationConfigError = ref("");
const automationConfigSchema = ref<any>(null);
const automationConfigUI = ref<any>({});
const automationConfigModel = ref<Record<string, any>>({});

const goodsTypeForm = reactive({
  id: null,
  code: "",
  name: "",
  active: true,
  sort_order: 0,
  automation_plugin_id: "",
  automation_instance_id: "",
  resize_enabled: true,
  refund_enabled: true
});

const safeJson = (s: string) => {
  try {
    return JSON.parse(String(s || "{}"));
  } catch {
    return null;
  }
};

const toOptionValue = (value: any) => {
  const num = Number(value);
  if (Number.isFinite(num) && Number.isInteger(num)) return num;
  return String(value ?? "").trim();
};

const applyEnumOptions = (schemaObj: any, uiObj: any, field: string, options: Array<{ value: any; label: string }>) => {
  if (!schemaObj || !schemaObj.properties || !schemaObj.properties[field] || !Array.isArray(options) || options.length === 0) {
    return;
  }
  const prop = schemaObj.properties[field];
  prop.enum = options.map((item) => item.value);
  prop.enumNames = options.map((item) => item.label);
  uiObj[field] = {
    ...(uiObj[field] || {}),
    "ui:widget": "select"
  };
};

const regionForm = reactive({ id: null, goods_type_id: null, name: "", code: "", active: true });
const lineForm = reactive({
  id: null,
  region_id: null,
  name: "",
  line_id: "",
  unit_core: 0,
  unit_mem: 0,
  unit_disk: 0,
  unit_bw: 0,
  add_core_min: -1,
  add_core_max: 0,
  add_core_step: 1,
  add_mem_min: -1,
  add_mem_max: 0,
  add_mem_step: 1,
  add_disk_min: -1,
  add_disk_max: 0,
  add_disk_step: 10,
  add_bw_min: -1,
  add_bw_max: 0,
  add_bw_step: 10,
  active: true,
  visible: true,
  capacity_remaining: -1,
  image_ids: []
});
const priceModes = [
  { value: "inherit", label: "沿用原策略" },
  { value: "manual", label: "手动定价" },
  { value: "follow", label: "跟随上游" },
  { value: "floor", label: "只涨不降" }
];
const priceModeLabel = (mode: string) => priceModes.find(item => item.value === mode)?.label;
const isAutoPrice = (mode: string) => mode === "follow" || mode === "floor";
const packageForm = reactive({
  id: null,
  name: "",
  plan_group_id: null,
  cores: 1,
  memory_gb: 1,
  disk_gb: 20,
  bandwidth_mbps: 1,
  cpu_model: "",
  port_num: 30,
  monthly_price: 0,
  integration_package_id: 0,
  price_sync: "inherit",
  price_percent: 100,
  active: true,
  visible: true,
  capacity_remaining: -1
});
const imageForm = reactive({ id: null, image_id: null, name: "", type: "linux", enabled: true });
const cycleForm = reactive({ id: null, name: "", months: 1, multiplier: 1, min_qty: 1, max_qty: 12, active: true });
const IMAGE_TYPE_OPTIONS = [
  { label: "Linux", value: "linux" },
  { label: "Windows", value: "windows" }
];

const formatCapacity = (value) => {
  const num = Number(value);
  if (!Number.isFinite(num)) return "-";
  if (num < 0) return "不限";
  if (num === 0) return "售罄";
  return String(num);
};

const capacityTagColor = (value) => {
  const num = Number(value);
  if (!Number.isFinite(num)) return "default";
  if (num < 0) return "green";
  if (num === 0) return "red";
  return "blue";
};

const lineNameById = (id) => {
  const match = lines.value.find((item) => Number(item.id) === Number(id));
  return match?.name || String(id || "-");
};

const regionNameById = (id) => {
  const match = regions.value.find((item) => Number(item.id) === Number(id));
  return match?.name || String(id || "-");
};

const toPositiveInt = (value) => {
  const num = Number(value);
  if (!Number.isFinite(num) || num <= 0) return null;
  return Math.trunc(num);
};

const resolveCloudLineId = (value) => {
  const numeric = toPositiveInt(value);
  if (!numeric) return null;
  const byId = lines.value.find((item) => Number(item.id) === numeric);
  const byIdLine = toPositiveInt(byId?.line_id);
  if (byIdLine) return byIdLine;
  const byLineId = lines.value.find((item) => Number(item.line_id) === numeric);
  const mapped = toPositiveInt(byLineId?.line_id);
  if (mapped) return mapped;
  return null;
};

const lineImageCountByLineId = (lineId) => {
  const id = Number(lineId);
  if (!Number.isFinite(id) || id <= 0) return 0;
  return Number(lineImageCountMap.value[id] || 0);
};

const LINE_NUMERIC_FIELDS = new Set([
  "region_id",
  "line_id",
  "unit_core",
  "unit_mem",
  "unit_disk",
  "unit_bw",
  "add_core_min",
  "add_core_max",
  "add_core_step",
  "add_mem_min",
  "add_mem_max",
  "add_mem_step",
  "add_disk_min",
  "add_disk_max",
  "add_disk_step",
  "add_bw_min",
  "add_bw_max",
  "add_bw_step",
  "capacity_remaining",
  "sort_order"
]);

const normalizeLinePayload = (source) => {
  const input = (source || {}) as Record<string, any>;
  const payload: Record<string, any> = {};
  Object.keys(input).forEach((key) => {
    if (key === "id" || key === "image_ids") return;
    const value = input[key];
    if (value === undefined || value === null || value === "") return;
    if (LINE_NUMERIC_FIELDS.has(key)) {
      const num = Number(value);
      if (Number.isFinite(num)) payload[key] = num;
      return;
    }
    payload[key] = value;
  });
  return payload;
};

const isWindowsType = (value) => String(value || "").toLowerCase().includes("win");
const isLinuxType = (value) => String(value || "").toLowerCase().includes("linux");
const formatImageType = (value) => (value ? String(value) : "-");
const typeTagColor = (value) => {
  if (isWindowsType(value)) return "blue";
  if (isLinuxType(value)) return "green";
  return "default";
};

const sortByString = (key) => (a, b) => String(a[key] ?? "").localeCompare(String(b[key] ?? ""));
const sortByNumber = (key) => (a, b) => Number(a[key] ?? 0) - Number(b[key] ?? 0);

const loadLineImages = async (lineId) => {
  const cloudLineId = resolveCloudLineId(lineId);
  if (!cloudLineId) {
    lineForm.image_ids = [];
    return;
  }
  const res = await listSystemImages({ line_id: cloudLineId });
  const items = res.data?.items || [];
  lineForm.image_ids = items.map((row) => row.id ?? row.ID).filter(Boolean);
};

const mapSystemImageRow = (row) => ({
  id: row.id ?? row.ID,
  image_id: row.image_id ?? row.ImageID,
  name: row.name ?? row.Name,
  type: row.type ?? row.Type,
  enabled: row.enabled ?? row.Enabled
});

const loadScopedImages = async () => {
  if (!imageLineId.value) {
    lineScopedImages.value = [];
    return;
  }
  const cloudLineId = resolveCloudLineId(imageLineId.value);
  if (!cloudLineId) {
    lineScopedImages.value = [];
    return;
  }
  const res = await listSystemImages({ line_id: cloudLineId });
  lineScopedImages.value = (res.data?.items || []).map(mapSystemImageRow);
};

const loadLineImageCounts = async () => {
  const map: Record<number, number> = {};
  const tasks = (lines.value || []).map(async (line) => {
    const localLineId = Number(line?.id || 0);
    if (!Number.isFinite(localLineId) || localLineId <= 0) return;
    const cloudLineId = resolveCloudLineId(localLineId);
    if (!cloudLineId) {
      map[localLineId] = 0;
      return;
    }
    const res = await listSystemImages({ line_id: cloudLineId });
    map[localLineId] = Array.isArray(res.data?.items) ? res.data.items.length : 0;
  });
  await Promise.all(tasks);
  lineImageCountMap.value = map;
};

const regionColumns = [
  { title: "ID", dataIndex: "id", key: "id", sorter: sortByNumber("id") },
  { title: "名称", dataIndex: "name", key: "name", sorter: sortByString("name") },
  { title: "代码", dataIndex: "code", key: "code", sorter: sortByString("code") },
  { title: "线路数量", dataIndex: "line_count", key: "line_count", sorter: sortByNumber("line_count") },
  { title: "状态", dataIndex: "active", key: "active", sorter: sortByNumber("active") },
  { title: "操作", key: "action" }
];

const lineColumns = [
  { title: "ID", dataIndex: "id", key: "id", sorter: sortByNumber("id") },
  {
    title: "地区",
    dataIndex: "region_id",
    key: "region_id",
    sorter: (a, b) => regionNameById(a.region_id).localeCompare(regionNameById(b.region_id))
  },
  { title: "名称", dataIndex: "name", key: "name", sorter: sortByString("name") },
  { title: "云线路 ID", dataIndex: "line_id", key: "line_id", sorter: sortByNumber("line_id") },
  { title: "CPU单价", dataIndex: "unit_core", key: "unit_core", sorter: sortByNumber("unit_core") },
  { title: "内存单价", dataIndex: "unit_mem", key: "unit_mem", sorter: sortByNumber("unit_mem") },
  { title: "磁盘单价", dataIndex: "unit_disk", key: "unit_disk", sorter: sortByNumber("unit_disk") },
  { title: "带宽单价", dataIndex: "unit_bw", key: "unit_bw", sorter: sortByNumber("unit_bw") },
  { title: "可见", dataIndex: "visible", key: "visible", sorter: sortByNumber("visible") },
  { title: "余量", dataIndex: "capacity_remaining", key: "capacity_remaining", sorter: sortByNumber("capacity_remaining") },
  { title: "启用", dataIndex: "active", key: "active", sorter: sortByNumber("active") },
  { title: "操作", key: "action" }
];

const packageColumns = [
  { title: "ID", dataIndex: "id", key: "id", sorter: sortByNumber("id") },
  { title: "名称", dataIndex: "name", key: "name", sorter: sortByString("name") },
  {
    title: "线路",
    dataIndex: "plan_group_id",
    key: "plan_group_id",
    sorter: (a, b) => lineNameById(a.plan_group_id).localeCompare(lineNameById(b.plan_group_id))
  },
  { title: "月费", dataIndex: "monthly_price", key: "monthly_price", sorter: sortByNumber("monthly_price") },
  { title: "端口数", dataIndex: "port_num", key: "port_num", sorter: sortByNumber("port_num") },
  { title: "可见", dataIndex: "visible", key: "visible", sorter: sortByNumber("visible") },
  { title: "余量", dataIndex: "capacity_remaining", key: "capacity_remaining", sorter: sortByNumber("capacity_remaining") },
  { title: "启用", dataIndex: "active", key: "active", sorter: sortByNumber("active") },
  { title: "操作", key: "action" }
];

const imageColumns = [
  { title: "ID", dataIndex: "id", key: "id", sorter: sortByNumber("id"), width: 80 },
  {
    title: "镜像 ID",
    dataIndex: "image_id",
    key: "image_id",
    sorter: sortByString("image_id"),
    width: 160,
    ellipsis: true
  },
  { title: "名称", dataIndex: "name", key: "name", sorter: sortByString("name") },
  { title: "类型", dataIndex: "type", key: "type", sorter: sortByString("type") },
  { title: "线路", key: "lines" },
  { title: "启用", dataIndex: "enabled", key: "enabled", sorter: sortByNumber("enabled") },
  { title: "操作", key: "action" }
];

const cycleColumns = [
  { title: "ID", dataIndex: "id", key: "id", sorter: sortByNumber("id") },
  { title: "名称", dataIndex: "name", key: "name", sorter: sortByString("name") },
  { title: "月数", dataIndex: "months", key: "months", sorter: sortByNumber("months") },
  { title: "倍率", dataIndex: "multiplier", key: "multiplier", sorter: sortByNumber("multiplier") },
  { title: "最小数量", dataIndex: "min_qty", key: "min_qty", sorter: sortByNumber("min_qty") },
  { title: "最大数量", dataIndex: "max_qty", key: "max_qty", sorter: sortByNumber("max_qty") },
  { title: "操作", key: "action" }
];

const load = async () => {
  if (!goodsTypeId.value) {
    regions.value = [];
    lines.value = [];
    packages.value = [];
    return;
  }
  const goodsTypeParam = goodsTypeId.value ? { goods_type_id: goodsTypeId.value } : undefined;
  const [regionRes, lineRes, packageRes, imageRes, cycleRes] = await Promise.all([
    listRegions(goodsTypeParam),
    listLines(goodsTypeParam),
    listPackages(goodsTypeParam),
    listSystemImages(),
    listBillingCycles()
  ]);
  regions.value = (regionRes.data?.items || []).map((row) => ({
    id: row.id ?? row.ID,
    goods_type_id: row.goods_type_id ?? row.GoodsTypeID,
    name: row.name ?? row.Name,
    code: row.code ?? row.Code,
    active: row.active ?? row.Active
  }));
  lines.value = (lineRes.data?.items || []).map((row) => ({
    id: row.id ?? row.ID,
    goods_type_id: row.goods_type_id ?? row.GoodsTypeID,
    region_id: row.region_id ?? row.RegionID,
    name: row.name ?? row.Name ?? row.line_name ?? row.LineName,
    line_id: row.line_id ?? row.LineID,
    unit_core: row.unit_core ?? row.UnitCore,
    unit_mem: row.unit_mem ?? row.UnitMem,
    unit_disk: row.unit_disk ?? row.UnitDisk,
    unit_bw: row.unit_bw ?? row.UnitBW,
    add_core_min: row.add_core_min ?? row.AddCoreMin,
    add_core_max: row.add_core_max ?? row.AddCoreMax,
    add_core_step: row.add_core_step ?? row.AddCoreStep,
    add_mem_min: row.add_mem_min ?? row.AddMemMin,
    add_mem_max: row.add_mem_max ?? row.AddMemMax,
    add_mem_step: row.add_mem_step ?? row.AddMemStep,
    add_disk_min: row.add_disk_min ?? row.AddDiskMin,
    add_disk_max: row.add_disk_max ?? row.AddDiskMax,
    add_disk_step: row.add_disk_step ?? row.AddDiskStep,
    add_bw_min: row.add_bw_min ?? row.AddBwMin,
    add_bw_max: row.add_bw_max ?? row.AddBwMax,
    add_bw_step: row.add_bw_step ?? row.AddBwStep,
    active: row.active ?? row.Active,
    visible: row.visible ?? row.Visible,
    capacity_remaining: row.capacity_remaining ?? row.CapacityRemaining
  }));
  const lineCounts = new Map<number, number>();
  for (const line of lines.value) {
    const regionId = Number(line.region_id);
    lineCounts.set(regionId, (lineCounts.get(regionId) || 0) + 1);
  }
  regions.value = regions.value.map((row) => ({ ...row, line_count: lineCounts.get(Number(row.id)) || 0 }));
  packages.value = (packageRes.data?.items || []).map((row) => ({
    id: row.id ?? row.ID,
    name: row.name ?? row.Name,
    goods_type_id: row.goods_type_id ?? row.GoodsTypeID,
    plan_group_id: row.plan_group_id ?? row.PlanGroupID,
    cores: row.cores ?? row.Cores,
    memory_gb: row.memory_gb ?? row.MemoryGB,
    disk_gb: row.disk_gb ?? row.DiskGB,
    bandwidth_mbps: row.bandwidth_mbps ?? row.BandwidthMB,
    cpu_model: row.cpu_model ?? row.CPUModel,
    port_num: row.port_num ?? row.PortNum,
    upstream_quotas: row.upstream_quotas,
    monthly_price: row.monthly_price ?? row.Monthly,
    integration_package_id: row.integration_package_id ?? row.IntegrationPackageID ?? 0,
    price_sync: row.price_sync || "inherit",
    price_percent: row.price_percent || 100,
    active: row.active ?? row.Active,
    visible: row.visible ?? row.Visible,
    capacity_remaining: row.capacity_remaining ?? row.CapacityRemaining
  }));
  systemImages.value = (imageRes.data?.items || []).map((row) => ({
    id: row.id ?? row.ID,
    image_id: row.image_id ?? row.ImageID,
    name: row.name ?? row.Name,
    type: row.type ?? row.Type,
    enabled: row.enabled ?? row.Enabled
  }));
  billingCycles.value = (cycleRes.data?.items || []).map((row) => ({
    id: row.id ?? row.ID,
    name: row.name ?? row.Name,
    months: row.months ?? row.Months,
    multiplier: row.multiplier ?? row.Multiplier,
    min_qty: row.min_qty ?? row.MinQty,
    max_qty: row.max_qty ?? row.MaxQty
  }));
  await loadLineImageCounts();
  await loadScopedImages();
};

const loadGoodsTypeList = async () => {
  const res = await listGoodsTypes();
  goodsTypes.value = (res.data?.items || []).map((row: any) => ({
    id: row.id ?? row.ID,
    code: row.code ?? row.Code,
    name: row.name ?? row.Name,
    active: row.active ?? row.Active,
    sort_order: row.sort_order ?? row.SortOrder,
    automation_plugin_id: row.automation_plugin_id ?? row.AutomationPluginID,
    automation_instance_id: row.automation_instance_id ?? row.AutomationInstanceID,
    plugin_base_url: row.plugin_base_url ?? ""
  }));
  if (!goodsTypeId.value && goodsTypeOptions.value.length) {
    goodsTypeId.value = goodsTypeOptions.value[0].value;
  }
};

const loadAutomationInstances = async () => {
  automationLoading.value = true;
  try {
    const res = await listAdminPlugins();
    const items = (res.data?.items || []).filter((item: any) => String(item.category || "") === "automation")
      .map((item: any) => ({
        ...item,
        plugin_id: String(item.plugin_id || "").trim(),
        instance_id: String(item.instance_id || "default").trim() || "default"
      }));
    automationPlugins.value = items;
    automationOptions.value = items.map((item: any) => {
      const pluginID = String(item.plugin_id || "").trim();
      const instanceID = String(item.instance_id || "default").trim() || "default";
      const enabled = !!(item.enabled ?? item.Enabled);
      return {
        value: toAutomationRef(pluginID, instanceID),
        label: `${pluginID}/${instanceID}${enabled ? "（启用）" : "（未启用）"}`
      };
    });
  } catch {
    // best-effort: plugin list may fail due to permission or disabled plugins;
    // catalog page should still load without it (catalog_readonly will default to false).
    automationPlugins.value = [];
    automationOptions.value = [];
  } finally {
    automationLoading.value = false;
  }
};

const loadAutomationConfigTemplate = async () => {
  const request = ++configRequest;
  initialConfig = "";
  optionsUnavailable.value = false;
  automationConfigLoading.value = false;
  automationConfigSchema.value = null;
  automationConfigUI.value = {};
  automationConfigModel.value = {};
  automationConfigError.value = "";
  const pluginID = String(goodsTypeForm.automation_plugin_id || "").trim();
  const instanceID = String(goodsTypeForm.automation_instance_id || "").trim();
  if (!pluginID || !instanceID) return;
  automationConfigLoading.value = true;
  try {
    const [schemaRes, cfgRes] = await Promise.all([
      getAdminPluginInstanceConfigSchema("automation", pluginID, instanceID),
      getAdminPluginInstanceConfig("automation", pluginID, instanceID)
    ]);
    if (request !== configRequest) return;
    const schemaObj = safeJson(schemaRes.data?.json_schema || "{}");
    const uiObj = safeJson(schemaRes.data?.ui_schema || "{}") || {};
    const cfgObj = safeJson(cfgRes.data?.config_json || "{}") || {};
    if (!schemaObj || String(schemaObj.type || "") !== "object") {
      automationConfigError.value = "插件未返回有效 object schema";
      return;
    }
    let properties = (schemaObj && schemaObj.properties) || {};
    const pluginIDNorm = String(pluginID || "").trim().toLowerCase();
    const isXiaoheiProxy = pluginIDNorm === "xiaohei_proxy" || pluginIDNorm.endsWith("/xiaohei_proxy");
    // Hard fallback: xiaohei_proxy must expose goods_type_id in UI even if plugin schema is stale.
    if (isXiaoheiProxy && (!properties || !properties.goods_type_id)) {
      schemaObj.properties = schemaObj.properties || {};
      schemaObj.properties.goods_type_id = {
        type: "integer",
        title: "上游商品类型 ID",
        description: "上游商品类型ID",
        minimum: 1
      };
      const req = Array.isArray(schemaObj.required) ? schemaObj.required.map(String) : [];
      if (!req.includes("goods_type_id")) req.push("goods_type_id");
      schemaObj.required = req;
      properties = schemaObj.properties || {};
    }
    if (isXiaoheiProxy && properties && properties.goods_type_id) {
      properties.goods_type_id.description = "填写上游系统的 goods_type_id（不是本地 ID）";
      properties.goods_type_id.enum = undefined;
      properties.goods_type_id.enumNames = undefined;
      uiObj.goods_type_id = {
        ...(uiObj.goods_type_id || {}),
        "ui:widget": "updown"
      };
    }
    const currentGoodsTypeID = Number(goodsTypeForm.id || 0);
    const saved = goodsTypes.value.find(item => Number(item.id) === currentGoodsTypeID);
    if (saved && currentGoodsTypeID > 0 &&
        toAutomationRef(saved.automation_plugin_id, saved.automation_instance_id) === selectedAutomationRef.value &&
        needsCatalogOptions(properties, isXiaoheiProxy)) {
      try {
        const optionsRes = await getGoodsTypeAutomationOptions(currentGoodsTypeID);
        const lineItems = optionsRes.data?.line_items || [];
        const productTypeItems = optionsRes.data?.product_type_items || lineItems;
        const packageItems = optionsRes.data?.package_items || [];
        const productItems = optionsRes.data?.product_items || packageItems;
        const billingCycleItems = optionsRes.data?.billing_cycle_items || [];
        const cancelTypeItems = optionsRes.data?.cancel_type_items || [];

        const lineOptions = lineItems
          .map((it) => {
            const id = toOptionValue(it?.id);
            if (id === "" || id === null || id === undefined) return null;
            return { value: id, label: `${id} - ${String(it?.name || "").trim() || "Line"}` };
          })
          .filter(Boolean) as Array<{ value: any; label: string }>;

        const productTypeOptions = productTypeItems
          .map((it) => {
            const id = toOptionValue(it?.id);
            if (id === "" || id === null || id === undefined) return null;
            return { value: id, label: `${id} - ${String(it?.name || "").trim() || "ProductType"}` };
          })
          .filter(Boolean) as Array<{ value: any; label: string }>;

        const packageOptions = packageItems
          .map((it) => {
            const id = toOptionValue(it?.id);
            if (id === "" || id === null || id === undefined) return null;
            const lineID = toOptionValue(it?.line_id);
            const linePrefix = lineID !== "" && lineID !== null && lineID !== undefined ? `Line ${lineID} / ` : "";
            return { value: id, label: `${linePrefix}${id} - ${String(it?.name || "").trim() || "Package"}` };
          })
          .filter(Boolean) as Array<{ value: any; label: string }>;

        const productOptions = productItems
          .map((it) => {
            const id = toOptionValue(it?.id);
            if (id === "" || id === null || id === undefined) return null;
            const lineID = toOptionValue(it?.line_id);
            const linePrefix = pluginIDNorm === "mofang_openapi" ? "PID " :
              lineID !== "" && lineID !== null && lineID !== undefined ? `Line ${lineID} / ` : "";
            return { value: id, label: `${linePrefix}${id} - ${String(it?.name || "").trim() || "Product"}` };
          })
          .filter(Boolean) as Array<{ value: any; label: string }>;

        const billingCycleOptions = billingCycleItems
          .map((it) => {
            const value = String(it?.value || "").trim();
            if (!value) return null;
            return { value, label: String(it?.label || value) };
          })
          .filter(Boolean) as Array<{ value: any; label: string }>;

        const cancelTypeOptions = cancelTypeItems
          .map((it) => {
            const value = String(it?.value || "").trim();
            if (!value) return null;
            return { value, label: String(it?.label || value) };
          })
          .filter(Boolean) as Array<{ value: any; label: string }>;

        applyEnumOptions(schemaObj, uiObj, "line_id", lineOptions);
        applyEnumOptions(schemaObj, uiObj, "product_type_id", productTypeOptions);
        if (!isXiaoheiProxy) applyEnumOptions(schemaObj, uiObj, "goods_type_id", productTypeOptions);
        applyEnumOptions(schemaObj, uiObj, "upstream_goods_type_id", productTypeOptions);
        applyEnumOptions(schemaObj, uiObj, "package_id", packageOptions);
        applyEnumOptions(schemaObj, uiObj, "product_id", productSelectorOptions(pluginIDNorm, cfgObj.product_id, productOptions));
        applyEnumOptions(schemaObj, uiObj, "billing_cycle", billingCycleOptions);
        applyEnumOptions(schemaObj, uiObj, "cancel_type", cancelTypeOptions);
      } catch {
        if (request === configRequest) optionsUnavailable.value = true;
      }
    }
    if (request !== configRequest) return;
    const model = clearConfirmations(properties, connectorDefaults(pluginIDNorm, properties, cfgObj));
    initialConfig = JSON.stringify(model);
    automationConfigSchema.value = schemaObj;
    automationConfigUI.value = uiObj;
    automationConfigModel.value = model;
  } catch (e: any) {
    if (request !== configRequest) return;
    const data = e?.response?.data || {};
    const missing = Array.isArray(data?.missing_fields) ? data.missing_fields.filter(Boolean) : [];
    if (String(data?.code || "") === "missing_required_config" && missing.length > 0) {
      automationConfigError.value = `${String(data?.error || "自动化实例配置不完整")}。缺少: ${missing.join(", ")}`;
    } else {
      automationConfigError.value = data?.error || "加载自动化实例配置模板失败";
    }
  } finally {
    if (request === configRequest) automationConfigLoading.value = false;
  }
};

const syncOpen = ref(false);
const syncBusy = ref(false);
const syncTarget = ref<{ id: number; name: string }>();
const syncScopes = ref<CatalogScope[]>([]);
const scopeOptions = [
  { value: "regions", label: "地区", note: "补充新地区，保留已有名称" },
  { value: "lines", label: "线路", note: "只新增线路，保留已有地区归属和附加项" },
  { value: "products", label: "套餐", note: "导入新套餐，使用上游报价作为初始月费" },
  { value: "images", label: "系统镜像", note: "更新镜像信息和线路可选的镜像列表" }
] as const;

const openSync = (id: number) => {
  const target = goodsTypes.value.find((item) => Number(item.id) === Number(id));
  if (!target || syncBusy.value) return;
  syncTarget.value = target;
  syncScopes.value = ["regions", "lines", "images"];
  syncOpen.value = true;
};

const submitSync = async () => {
  if (!syncTarget.value || syncBusy.value || !syncScopes.value.length) return;
  syncBusy.value = true;
  try {
    const { data } = await syncGoodsTypeAutomation(syncTarget.value.id, syncScopes.value);
    const detail = scopeOptions.filter((item) => syncScopes.value.includes(item.value))
      .map((item) => item.label + "新增 " + data[item.value]);
    if (data.kept_products) detail.push("保留已有套餐 " + data.kept_products);
    if (data.skipped_price) detail.push("跳过零价或无报价套餐 " + data.skipped_price);
    if (data.skipped_lines) detail.push("跳过未关联线路 " + data.skipped_lines);
    syncOpen.value = false;
    message.success("同步完成，" + detail.join("，"), 6000);
    await load();
  } finally {
    syncBusy.value = false;
  }
};

const openGoodsType = async (record?: any) => {
  if (record) {
    Object.assign(goodsTypeForm, { resize_enabled: true, refund_enabled: true }, record);
    try {
      const capRes = await getGoodsTypeCapabilities(record.id);
      const caps = capRes.data || {};
      goodsTypeForm.resize_enabled = !!caps.resize_enabled;
      goodsTypeForm.refund_enabled = !!caps.refund_enabled;
    } catch {
      goodsTypeForm.resize_enabled = true;
      goodsTypeForm.refund_enabled = true;
    }
  } else {
    Object.assign(goodsTypeForm, {
      id: null,
      code: "",
      name: "",
      active: true,
      sort_order: 0,
      automation_plugin_id: "lightboat",
      automation_instance_id: "default",
      resize_enabled: true,
      refund_enabled: true
    });
  }
  loadAutomationInstances();
  loadAutomationConfigTemplate();
  goodsTypeOpen.value = true;
};

const submitGoodsType = async () => {
  if (goodsTypeSaving.value || automationConfigLoading.value || pendingConfirmation.value || financeConfigUnavailable.value) return;
  let draft: Record<string, any>;
  try {
    draft = parseConfigTemplates(automationConfigSchema.value?.properties || {}, automationConfigModel.value);
  } catch (error) {
    message.error((error as Error).message);
    return;
  }
  const original = safeJson(initialConfig) || {};
  for (const [key, field] of Object.entries<any>(automationConfigSchema.value?.properties || {})) {
    if ((field.format === "password" || field["x-secret"]) && !draft[key] && original[key]) draft[key] = original[key];
  }
  const config = JSON.stringify(draft);
  const saveConfig = automationConfigSchema.value && config !== initialConfig;
  goodsTypeSaving.value = true;
  try {
    const payload = { ...goodsTypeForm } as Record<string, any>;
    const resizeEnabled = !!goodsTypeForm.resize_enabled;
    const refundEnabled = !financeRefundLocked.value && !!goodsTypeForm.refund_enabled;
    delete payload.resize_enabled;
    delete payload.refund_enabled;
    let currentGoodsTypeID = Number(payload.id || 0);
    if (payload.id) {
      await updateGoodsType(payload.id, payload);
    } else {
      const res = await createGoodsType(payload);
      currentGoodsTypeID = Number(res?.data?.id || res?.data?.ID || 0);
    }
    if (currentGoodsTypeID > 0) {
      await updateGoodsTypeCapabilities(currentGoodsTypeID, {
        resize_enabled: resizeEnabled,
        refund_enabled: refundEnabled
      });
    }
    if (saveConfig && payload.automation_plugin_id && payload.automation_instance_id) {
      await updateAdminPluginInstanceConfig(
        "automation",
        String(payload.automation_plugin_id),
        String(payload.automation_instance_id),
        config
      );
    }
    message.success("商品类型已保存");
    goodsTypeOpen.value = false;
    await loadGoodsTypeList();
  } finally {
    goodsTypeSaving.value = false;
  }
};

const removeGoodsType = (record: any) => {
  Modal.confirm({
    title: "确认删除该商品类型?",
    onOk: async () => {
      await deleteGoodsType(record.id);
      message.success("已删除");
      await loadGoodsTypeList();
    }
  });
};

const isOpenIDCPlugin = (record: any): boolean => !!record?.plugin_base_url;

const openGoodsTypeManage = (record: any) => {
  const url = record?.plugin_base_url;
  if (!url) { message.warning("插件管理地址未配置"); return; }
  window.open(url, "_blank", "noopener");
};

watch(goodsTypeId, async () => {
  resetRegion();
  await load();
});

watch(imageLineId, async () => {
  await loadScopedImages();
});

const changeAutomation = (value: unknown) => {
  const raw = String(value || "").trim();
  if (raw === selectedAutomationRef.value) return;
  const idx = raw.indexOf(":");
  goodsTypeForm.automation_plugin_id = idx > 0 ? raw.slice(0, idx) : "";
  goodsTypeForm.automation_instance_id = idx > 0 ? raw.slice(idx + 1) : "";
  loadAutomationConfigTemplate();
};

const openRegion = (record) => {
  if (record) Object.assign(regionForm, record);
  else Object.assign(regionForm, { id: null, goods_type_id: goodsTypeId.value || null, name: "", code: "", active: true });
  regionOpen.value = true;
};

const submitRegion = async () => {
  if (!regionForm.goods_type_id) {
    regionForm.goods_type_id = goodsTypeId.value || null;
  }
  if (regionForm.id) {
    await updateRegion(regionForm.id, regionForm);
  } else {
    await createRegion(regionForm);
  }
  message.success("已保存地区");
  regionOpen.value = false;
  load();
};

const resetRegion = () => Object.assign(regionForm, { id: null, goods_type_id: goodsTypeId.value || null, name: "", code: "", active: true });

const removeRegion = (record) => {
  Modal.confirm({
    title: "确认删除该地区?",
    onOk: async () => {
      await deleteRegion(record.id);
      message.success("已删除");
      load();
    }
  });
};

// 地区启用/禁用开关，使用独立端点，不受 catalog_readonly 限制
const regionActiveBusy = reactive<Record<number, boolean>>({});
const toggleRegionActive = async (record: any, nextActive: boolean) => {
  const rid = record?.id;
  if (!rid) return;
  regionActiveBusy[rid] = true;
  try {
    await setRegionActive(rid, nextActive);
    record.active = nextActive;
    message.success(nextActive ? "已启用" : "已停用");
  } catch (e: any) {
    message.error(e?.message || "操作失败");
  } finally {
    regionActiveBusy[rid] = false;
  }
};

const bulkRemoveRegions = () => {
  Modal.confirm({
    title: `确认删除所选 ${selectedRegionKeys.value.length} 个地区?`,
    onOk: async () => {
      await bulkDeleteRegions(selectedRegionKeys.value);
      selectedRegionKeys.value = [];
      message.success("已批量删除");
      load();
    }
  });
};

const openLine = async (record) => {
  if (record) {
    Object.assign(lineForm, record);
  } else {
    resetLine();
  }
  lineOpen.value = true;
  if (record?.id) {
    await loadLineImages(record.id ?? record.ID);
  } else {
    lineForm.image_ids = [];
  }
};

const resetLine = () =>
  Object.assign(lineForm, {
    id: null,
    region_id: null,
    name: "",
    line_id: "",
    unit_core: 0,
    unit_mem: 0,
    unit_disk: 0,
    unit_bw: 0,
    add_core_min: -1,
    add_core_max: 0,
    add_core_step: 1,
    add_mem_min: -1,
    add_mem_max: 0,
    add_mem_step: 1,
    add_disk_min: -1,
    add_disk_max: 0,
    add_disk_step: 10,
    add_bw_min: -1,
    add_bw_max: 0,
    add_bw_step: 10,
    active: true,
    visible: true,
    capacity_remaining: -1,
    image_ids: []
  });

const submitLine = async () => {
  const imageIDs = Array.isArray(lineForm.image_ids) ? lineForm.image_ids : [];
  const payload = normalizeLinePayload(lineForm);
  let res;
  if (lineForm.id) {
    res = await updateLine(lineForm.id, payload);
  } else {
    res = await createLine(payload);
  }
  const lineId = lineForm.id ?? res?.data?.id ?? res?.data?.ID;
  if (lineId) {
    await setLineSystemImages(lineId, { image_ids: imageIDs });
  }
  message.success("已保存线路");
  lineOpen.value = false;
  load();
};

// 目录只读插件：仅允许切换线路启用/禁用状态
const toggleLineActive = async (record) => {
  const newActive = !record.active;
  await updateLine(record.id, { active: newActive });
  message.success(newActive ? "已启用" : "已禁用");
  load();
};

// 需求4：线路启用/禁用开关（仅更新本地 active 字段，不触发 HostAgent 上游同步）
const lineActiveBusy = reactive<Record<number, boolean>>({});
const toggleLineActiveSwitch = async (record: any, nextActive: boolean) => {
  const rid = record?.id;
  if (!rid) return;
  lineActiveBusy[rid] = true;
  try {
    await updateLine(rid, { active: nextActive });
    record.active = nextActive;
    message.success(nextActive ? "已启用" : "已停用");
  } catch (e: any) {
    // 反写失败时 UI 不改（switch 自动回弹到上一状态）
    message.error(extractUpstreamErrorMessage(e));
  } finally {
    lineActiveBusy[rid] = false;
  }
};

const hostAgentBaseURL = computed(() => {
  const url = selectedGoodsType.value?.plugin_base_url || "";
  return url.replace(/\/$/, "");
});
const canOpenHostAgent = computed(() => !!hostAgentBaseURL.value);

// 需求4：PlanGroup.name 即 HostAgent hs_name
const resolveHsNameFromLine = (record: any): string => String(record?.name || "").trim();

const openLineVMs = (record: any) => {
  const base = hostAgentBaseURL.value;
  const hs = resolveHsNameFromLine(record);
  if (!base || !hs) {
    message.warning("HostAgent 管理地址未配置");
    return;
  }
  window.open(`${base.replace(/\/$/, "")}/hosts/${encodeURIComponent(hs)}/vms`, "_blank", "noopener");
};

const openLineHost = (record: any) => {
  const base = hostAgentBaseURL.value;
  const hs = resolveHsNameFromLine(record);
  if (!base || !hs) {
    message.warning("HostAgent 管理地址未配置");
    return;
  }
  window.open(`${base.replace(/\/$/, "")}/hosts/${encodeURIComponent(hs)}`, "_blank", "noopener");
};

const removeLine = (record) => {
  Modal.confirm({
    title: "确认删除该线路?",
    onOk: async () => {
      await deleteLine(record.id);
      message.success("已删除");
      load();
    }
  });
};

const bulkRemoveLines = () => {
  Modal.confirm({
    title: `确认删除所选 ${selectedLineKeys.value.length} 条线路?`,
    onOk: async () => {
      await bulkDeleteLines(selectedLineKeys.value);
      selectedLineKeys.value = [];
      message.success("已批量删除");
      load();
    }
  });
};

const priceHelp = computed(() => {
  if (packageForm.price_sync === "manual") return "库存与目录同步都会保留手动月费。";
  if (packageForm.price_sync === "inherit") return "按原目录策略同步，直接改价会切换为手动定价。";
  const policy = packageForm.price_sync === "floor" ? "只在计算结果高于当前月费时更新。" : "月费可上调或下调。";
  return `下次同步时按插件报价 × ${packageForm.price_percent || 100}% 更新。${policy}`;
});
const onMonthlyEdit = () => {
  if (packageForm.integration_package_id && packageForm.price_sync === "inherit") packageForm.price_sync = "manual";
};

const quotaSummary = computed(() => {
  const q = packages.value.find(item => item.id === packageForm.id)?.upstream_quotas;
  if (!q) return "";
  return [
    q.snapshot_num != null && `快照 ${q.snapshot_num} 个`,
    q.backup_num != null && `备份 ${q.backup_num} 个`,
    q.traffic != null && `流量 ${q.traffic} GB`,
    q.ipnum != null && `IP ${q.ipnum} 个`,
    q.nat_domain_num != null && `域名 ${q.nat_domain_num} 个`,
    q.is_nat === 1 && "NAT"
  ].filter(Boolean).join(" · ");
});

const openPackage = async (record) => {
  if (record) {
    const { upstream_quotas, ...editable } = record;
    Object.assign(packageForm, editable);
  }
  else {
    resetPackage();
    if (packageLineId.value && packageLineId.value !== "all") {
      packageForm.plan_group_id = packageLineId.value;
    }
  }
  packageOpen.value = true;
};

const resetPackage = () =>
  Object.assign(packageForm, {
    id: null,
    name: "",
    plan_group_id: null,
    cores: 1,
    memory_gb: 1,
    disk_gb: 20,
    bandwidth_mbps: 1,
    cpu_model: "",
    port_num: 30,
    monthly_price: 0,
    integration_package_id: 0,
    price_sync: "inherit",
    price_percent: 100,
    active: true,
    visible: true,
    capacity_remaining: -1
  });

const packageFormRef = ref();
const packageSaving = ref(false);
const packageRules = {
  name: [{ required: true, message: "请输入套餐名称" }, { whitespace: true, message: "名称不能为空格" }],
  plan_group_id: [{ required: true, message: "请选择线路" }],
  ...Object.fromEntries(["cores", "memory_gb", "disk_gb", "bandwidth_mbps", "monthly_price"].map(key =>
    [key, [{ required: true, message: "请填写数值" }]]
  ))
};
const submitPackage = async () => {
  if (packageSaving.value || await packageFormRef.value?.validate() !== true) return;
  if (isAutoPrice(packageForm.price_sync) && (!Number.isInteger(packageForm.price_percent) || packageForm.price_percent < 1 || packageForm.price_percent > 10000)) {
    message.error("报价比例请填 1 到 10000 的整数");
    return;
  }
  packageSaving.value = true;
  try {
    if (packageForm.id) {
      // Binding belongs to the selected upstream package. Never overwrite a
      // concurrent rebind or a freshly synchronized price with drawer state.
      const { integration_package_id, ...changes } = packageForm;
      const payload: Record<string, unknown> = { ...changes };
      if (!integration_package_id) {
        delete payload.price_sync;
        delete payload.price_percent;
      } else if (isAutoPrice(changes.price_sync)) {
        delete payload.monthly_price;
      }
      await updatePackage(packageForm.id, payload);
    } else {
      await createPackage(packageForm);
    }
    message.success("已保存套餐");
    packageOpen.value = false;
    load();
  } catch (e: any) {
    // 强一致——反写失败时后端返回 502
    const msg = extractUpstreamErrorMessage(e);
    message.error(msg);
  } finally {
    packageSaving.value = false;
  }
};

const removePackage = (record) => {
  Modal.confirm({
    title: "确认删除该套餐?",
    content: "删除后会同步清理上游套餐设置（如果支持）",
    onOk: async () => {
      try {
        await deletePackage(record.id);
        message.success("已删除");
        load();
      } catch (e: any) {
        message.error(extractUpstreamErrorMessage(e));
      }
    }
  });
};

// 从后端统一错误结构中提取用户可读信息，优先展示上游反写问题
const extractUpstreamErrorMessage = (e: any): string => {
  const raw = e?.response?.data?.error || e?.message || "";
  const code = e?.response?.data?.code || "";
  if (typeof code === "string" && code.startsWith("upstream_")) {
    if (code === "upstream_host_enable_failed") return `HostAgent 启用/禁用失败：${raw}`;
    if (code === "upstream_upsert_plan_failed") return `HostAgent 写入套餐失败：${raw}`;
    if (code === "upstream_delete_plan_failed") return `HostAgent 删除套餐失败：${raw}`;
    if (code === "upstream_config_error") return `HostAgent 连接配置错误：${raw}`;
    return `HostAgent 同步失败：${raw}`;
  }
  return raw || "操作失败";
};

const bulkRemovePackages = () => {
  Modal.confirm({
    title: `确认删除所选 ${selectedPackageKeys.value.length} 个套餐?`,
    onOk: async () => {
      await bulkDeletePackages(selectedPackageKeys.value);
      selectedPackageKeys.value = [];
      message.success("已批量删除");
      load();
    }
  });
};

const openImage = (record) => {
  if (record) {
    Object.assign(imageForm, {
      id: record.id ?? null,
      image_id: Number(record.image_id ?? 0) || null,
      name: record.name ?? "",
      type: String(record.type || "").toLowerCase() || "linux",
      enabled: !!record.enabled
    });
  }
  else resetImage();
  imageOpen.value = true;
};

const resetImage = () => Object.assign(imageForm, { id: null, image_id: null, name: "", type: "linux", enabled: true });

const submitImage = async () => {
  const imageID = Number(imageForm.image_id || 0);
  if (!Number.isInteger(imageID) || imageID <= 0) {
    message.error("镜像 ID 必须是正整数");
    return;
  }
  const imageType = String(imageForm.type || "").trim().toLowerCase();
  if (!["linux", "windows"].includes(imageType)) {
    message.error("请选择镜像类型");
    return;
  }
  const payload = {
    id: imageForm.id,
    image_id: imageID,
    name: String(imageForm.name || "").trim(),
    type: imageType,
    enabled: !!imageForm.enabled
  };
  if (imageForm.id) {
    await updateSystemImage(imageForm.id, payload);
  } else {
    await createSystemImage(payload);
  }
  message.success("已保存镜像");
  imageOpen.value = false;
  load();
};

const removeImage = (record) => {
  Modal.confirm({
    title: "确认删除该镜像?",
    onOk: async () => {
      await deleteSystemImage(record.id);
      message.success("已删除");
      load();
    }
  });
};

const bulkRemoveImages = () => {
  Modal.confirm({
    title: `确认删除所选 ${selectedImageKeys.value.length} 个镜像?`,
    onOk: async () => {
      await bulkDeleteSystemImages(selectedImageKeys.value);
      selectedImageKeys.value = [];
      message.success("已批量删除");
      load();
    }
  });
};

// 镜像启用开关
const imageEnabledBusy = reactive<Record<number, boolean>>({});
const toggleImageEnabled = async (record: any, nextEnabled: boolean) => {
  const rid = record?.id;
  if (!rid) return;
  imageEnabledBusy[rid] = true;
  try {
    await updateSystemImage(rid, { enabled: nextEnabled });
    record.enabled = nextEnabled;
    message.success(nextEnabled ? "已启用" : "已停用");
  } catch (e: any) {
    message.error(extractUpstreamErrorMessage(e));
  } finally {
    imageEnabledBusy[rid] = false;
  }
};
const syncImages = async () => {
  if (!imageLineId.value) {
    message.error("请先选择线路再同步镜像");
    return;
  }
  const cloudLineId = resolveCloudLineId(imageLineId.value);
  if (!cloudLineId) {
    message.error("无法解析线路 ID");
    return;
  }
  await syncSystemImages({ line_id: cloudLineId, plan_group_id: imageLineId.value });
  message.success("已触发同步");
  await load();
};

const batchForm = reactive({
  plan_group_id: null,
  cpu_min: 1,
  cpu_max: 8,
  cpu_step: 1,
  memory_ratio: 2,
  memory_min: 1,
  memory_max: 128,
  disk_min: 20,
  disk_max: 200,
  disk_step: 20,
  bw_min: 1,
  bw_max: 100,
  bw_step: 5,
  port_num: 30,
  cpu_model: "",
  price_multiplier: 1,
  total_cost: 0,
  active: true,
  visible: true,
  total_cores: 0,
  total_mem: 0,
  total_disk: 0,
  total_bw: 0,
  overcommit_enabled: false,
  overcommit_ratio: 1
});

const batchColumns = [
  { title: "名称", dataIndex: "name", key: "name" },
  { title: "CPU", dataIndex: "cores", key: "cores" },
  { title: "内存", dataIndex: "memory_gb", key: "memory_gb" },
  { title: "存储", dataIndex: "disk_gb", key: "disk_gb" },
  { title: "带宽", dataIndex: "bandwidth_mbps", key: "bandwidth_mbps" },
  { title: "月费", dataIndex: "monthly_price", key: "monthly_price" },
  { title: "余量", dataIndex: "capacity_remaining", key: "capacity_remaining" }
];

const openBatch = () => {
  if (packageLineId.value && packageLineId.value !== "all") {
    batchForm.plan_group_id = packageLineId.value;
  }
  batchOpen.value = true;
};

const closeBatch = () => {
  batchOpen.value = false;
};

const clearGenerated = () => {
  generatedPackages.value = [];
};

const calcCapacity = (cores, memory, disk, bandwidth) => {
  const multiplier = batchForm.overcommit_enabled ? Number(batchForm.overcommit_ratio || 1) : 1;
  const totals = {
    cores: Number(batchForm.total_cores || 0) * multiplier,
    mem: Number(batchForm.total_mem || 0) * multiplier,
    disk: Number(batchForm.total_disk || 0) * multiplier,
    bw: Number(batchForm.total_bw || 0) * multiplier
  };
  const candidates = [];
  if (totals.cores > 0 && cores > 0) candidates.push(Math.floor(totals.cores / cores));
  if (totals.mem > 0 && memory > 0) candidates.push(Math.floor(totals.mem / memory));
  if (totals.disk > 0 && disk > 0) candidates.push(Math.floor(totals.disk / disk));
  if (totals.bw > 0 && bandwidth > 0) candidates.push(Math.floor(totals.bw / bandwidth));
  if (!candidates.length) return -1;
  return Math.max(0, Math.min(...candidates));
};

const generatePackages = () => {
  if (!batchForm.plan_group_id) {
    message.error("请选择线路");
    return;
  }
  const line = lines.value.find((item) => Number(item.id) === Number(batchForm.plan_group_id));
  if (!line) {
    message.error("线路信息未加载");
    return;
  }
  const cpuMin = Number(batchForm.cpu_min || 0);
  const cpuMax = Number(batchForm.cpu_max || 0);
  const cpuStep = Math.max(1, Number(batchForm.cpu_step || 1));
  const diskMin = Number(batchForm.disk_min || 0);
  const diskMax = Number(batchForm.disk_max || 0);
  const diskStep = Math.max(1, Number(batchForm.disk_step || 1));
  const bwMin = Number(batchForm.bw_min || 0);
  const bwMax = Number(batchForm.bw_max || 0);
  const bwStep = Math.max(1, Number(batchForm.bw_step || 1));
  const memoryRatio = Number(batchForm.memory_ratio || 0);
  const memoryMin = Number(batchForm.memory_min || 0);
  const memoryMax = Number(batchForm.memory_max || 0);
  if (!cpuMin || !cpuMax || cpuMax < cpuMin) {
    message.error("CPU 范围不正确");
    return;
  }
  if (!diskMin || !diskMax || diskMax < diskMin) {
    message.error("存储范围不正确");
    return;
  }
  if (!bwMin || !bwMax || bwMax < bwMin) {
    message.error("带宽范围不正确");
    return;
  }
  if (!memoryRatio) {
    message.error("内存比率需大于 0");
    return;
  }
  const items = [];
  let priceMultiplier = Number(batchForm.price_multiplier || 1);
  const totalCost = Number(batchForm.total_cost || 0);
  if (totalCost > 0) {
    const baseCost =
      Number(line.unit_core || 0) * Number(batchForm.total_cores || 0) +
      Number(line.unit_mem || 0) * Number(batchForm.total_mem || 0) +
      Number(line.unit_disk || 0) * Number(batchForm.total_disk || 0) +
      Number(line.unit_bw || 0) * Number(batchForm.total_bw || 0);
    if (baseCost > 0) {
      priceMultiplier = totalCost / baseCost;
    }
  }
  for (let cpu = cpuMin; cpu <= cpuMax; cpu += cpuStep) {
    let memory = Math.round(cpu * memoryRatio);
    if (memoryMin && memory < memoryMin) memory = memoryMin;
    if (memoryMax && memory > memoryMax) continue;
    for (let disk = diskMin; disk <= diskMax; disk += diskStep) {
      for (let bw = bwMin; bw <= bwMax; bw += bwStep) {
        const monthlyBase =
          Number(line.unit_core || 0) * cpu +
          Number(line.unit_mem || 0) * memory +
          Number(line.unit_disk || 0) * disk +
          Number(line.unit_bw || 0) * bw;
        const monthlyPrice = Number((monthlyBase * priceMultiplier).toFixed(2));
        const capacityRemaining = calcCapacity(cpu, memory, disk, bw);
        items.push({
          key: `${cpu}-${memory}-${disk}-${bw}`,
          name: `${cpu}C${memory}G ${disk}G ${bw}M`,
          plan_group_id: batchForm.plan_group_id,
          cores: cpu,
          memory_gb: memory,
          disk_gb: disk,
          bandwidth_mbps: bw,
          cpu_model: batchForm.cpu_model,
          port_num: batchForm.port_num,
          monthly_price: monthlyPrice,
          active: batchForm.active,
          visible: batchForm.visible,
          capacity_remaining: capacityRemaining
        });
      }
    }
  }
  if (!items.length) {
    message.warning("未生成任何套餐，请检查条件");
    generatedPackages.value = [];
    return;
  }
  const maxRows = 200;
  if (items.length > maxRows) {
    message.warning(`生成数量过多，已截断至 ${maxRows} 条`);
  }
  generatedPackages.value = items.slice(0, maxRows);
};

const applyGenerated = async () => {
  if (!generatedPackages.value.length) return;
  Modal.confirm({
    title: `确认批量创建 ${generatedPackages.value.length} 个套餐?`,
    onOk: async () => {
      for (const item of generatedPackages.value) {
        const payload = { ...item };
        delete payload.key;
        await createPackage(payload);
      }
      message.success("已批量创建套餐");
      generatedPackages.value = [];
      batchOpen.value = false;
      load();
    }
  });
};

const openCycle = (record) => {
  if (record) Object.assign(cycleForm, record);
  else resetCycle();
  cycleOpen.value = true;
};

const resetCycle = () => Object.assign(cycleForm, { id: null, name: "", months: 1, multiplier: 1, min_qty: 1, max_qty: 12, active: true });

const submitCycle = async () => {
  if (cycleForm.id) {
    await updateBillingCycle(cycleForm.id, cycleForm);
  } else {
    await createBillingCycle(cycleForm);
  }
  message.success("已保存周期");
  cycleOpen.value = false;
  load();
};

const removeCycle = (record) => {
  Modal.confirm({
    title: "确认删除该周期?",
    onOk: async () => {
      await deleteBillingCycle(record.id);
      message.success("已删除");
      load();
    }
  });
};

const bulkRemoveCycles = () => {
  Modal.confirm({
    title: `确认删除所选 ${selectedCycleKeys.value.length} 个周期?`,
    onOk: async () => {
      await bulkDeleteBillingCycles(selectedCycleKeys.value);
      selectedCycleKeys.value = [];
      message.success("已批量删除");
      load();
    }
  });
};

onMounted(async () => {
  // loadAutomationInstances is best-effort: don't block catalog if plugin API fails
  loadAutomationInstances();
  await loadGoodsTypeList();
  await load();
});
</script>

<style scoped>
.catalog-scopes {
  display: grid;
  gap: 18px;
  margin: 4px 0 18px;
}
.catalog-scopes :deep(.t-checkbox) {
  margin: 0;
  align-items: flex-start;
  white-space: normal;
}
.scope-note {
  display: block;
  margin-top: 3px;
  color: var(--td-text-color-secondary);
  font-size: 13px;
}
</style>
