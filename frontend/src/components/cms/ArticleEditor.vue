<script setup>
import { computed, ref, watch } from 'vue';
import { EditorContent, useEditor } from '@tiptap/vue-3';
import StarterKit from '@tiptap/starter-kit';
import Image from '@tiptap/extension-image';
import TextAlign from '@tiptap/extension-text-align';
import {
  RollbackIcon,
  RollfrontIcon,
  ListIcon,
  ListNumberedIcon,
  LinkIcon,
  ImageIcon,
  QuoteIcon,
  CodeIcon,
  ClearFormattingIcon,
  LinkUnlinkIcon,
} from 'tdesign-icons-vue-next';
import { listUploads, uploadFile } from '@/services/admin';
import { message } from 'ant-design-vue';
import { Button as TButton, Input as TInput, RadioGroup as TRadioGroup } from 'tdesign-vue-next';
import { cleanArticle, imageURL, validLink } from './article';
import './article.css';
const props = defineProps({ modelValue: String, title: String, summary: String, cover: String });
const emit = defineEmits(['update:modelValue', 'cover']);
const mode = ref(
    /<(table|iframe|video|audio|details|figure|section|div)\b/i.test(props.modelValue || '') ? 'HTML' : '编辑',
  ),
  tool = ref(''),
  url = ref(''),
  alt = ref(''),
  assets = ref([]),
  uploading = ref(false),
  count = ref(0);
const html = computed(() => cleanArticle(props.modelValue));
const editor = useEditor({
  extensions: [
    StarterKit.configure({ link: { openOnClick: false, autolink: false } }),
    Image.configure({ allowBase64: true }),
    TextAlign.configure({ types: ['heading', 'paragraph'] }),
  ],
  content: html.value,
  editorProps: {
    attributes: { class: 'story-text', role: 'textbox', 'aria-label': '文章正文' },
    handlePaste: (_, event) => {
      const file = event.clipboardData?.files?.[0];
      if (file?.type.startsWith('image/')) {
        upload(file, true);
        return true;
      }
      return false;
    },
    transformPastedHTML: cleanArticle,
  },
  onCreate: ({ editor }) => (count.value = editor.getText().trim().length),
  onUpdate: ({ editor }) => {
    count.value = editor.getText().trim().length;
    emit('update:modelValue', editor.getHTML());
  },
});
const tools = [
  ['撤销', RollbackIcon, 'undo'],
  ['重做', RollfrontIcon, 'redo'],
  ['加粗', 'B', 'toggleBold', 'bold'],
  ['斜体', 'I', 'toggleItalic', 'italic'],
  ['下划线', 'U', 'toggleUnderline', 'underline'],
  ['删除线', 'S', 'toggleStrike', 'strike'],
  ['无序列表', ListIcon, 'toggleBulletList', 'bulletList'],
  ['有序列表', ListNumberedIcon, 'toggleOrderedList', 'orderedList'],
  ['引用', QuoteIcon, 'toggleBlockquote', 'blockquote'],
  ['代码块', CodeIcon, 'toggleCodeBlock', 'codeBlock'],
  ['插入链接', LinkIcon, 'link', 'link'],
  ['移除链接', LinkUnlinkIcon, 'unsetLink'],
  ['插入图片', ImageIcon, 'image'],
  ['清除格式', ClearFormattingIcon, 'clear'],
];
const modes = ['编辑', 'HTML', '预览'];
watch(mode, (_, prev) => {
  if (prev === 'HTML' && editor.value) {
    editor.value.commands.setContent(html.value, { emitUpdate: false });
    count.value = editor.value.getText().trim().length;
  }
  tool.value = '';
});
async function open(kind) {
  tool.value = tool.value === kind ? '' : kind;
  url.value = kind === 'link' ? (editor.value.getAttributes('link').href || '').replace(/^#\//, '/') : '';
  alt.value = '';
  if (kind !== 'link')
    try {
      assets.value = (await listUploads({ limit: 60 })).data.items.filter((x) => imageURL(x.url));
    } catch {
      message.warning('读取媒体资源失败');
    }
}
function run(action) {
  if (action === 'link' || action === 'image') return open(action);
  const chain = editor.value.chain().focus();
  if (action === 'clear') chain.unsetAllMarks().clearNodes().run();
  else chain[action]().run();
}
function insert() {
  const src = url.value.trim();
  if (tool.value === 'link') {
    if (!validLink(src)) return message.warning('请输入站内路径或 HTTP(S) 链接');
    const href = src;
    const chain = editor.value.chain().focus();
    if (editor.value.state.selection.empty && !editor.value.isActive('link'))
      chain.insertContent({ type: 'text', text: src, marks: [{ type: 'link', attrs: { href } }] }).run();
    else chain.extendMarkRange('link').setLink({ href }).run();
  } else {
    if (!imageURL(src)) return message.warning('请选择图片或填写有效图片地址');
    if (tool.value === 'cover') emit('cover', src);
    else editor.value.chain().focus().setImage({ src, alt: alt.value }).run();
  }
  tool.value = '';
}
async function upload(file, paste = false) {
  if (!file || uploading.value) return;
  if (file.size > 20 * 1024 * 1024 || !/^image\/(png|jpeg|webp|gif)$/.test(file.type))
    return message.warning('请选择不超过 20 MB 的 PNG、JPG、WebP 或 GIF 图片');
  uploading.value = true;
  try {
    const image = (await uploadFile(file)).data;
    if (paste) tool.value = 'image';
    url.value = image.url;
    insert();
  } catch (e) {
    message.error(e.message || '上传失败');
  } finally {
    uploading.value = false;
  }
}
defineExpose({ pickCover: () => open('cover'), uploading });
</script>
<template>
  <div class="writer">
    <div class="modebar">
      <t-radio-group theme="button" variant="default-filled" v-model="mode" :options="modes" />
      <small>{{ mode === 'HTML' ? (modelValue || '').length + ' 个字符' : count + ' 字' }}</small>
    </div>
    <div class="toolbar" v-if="editor && mode === '编辑'">
      <select
        aria-label="段落样式"
        :value="[1, 2, 3].find((level) => editor.isActive('heading', { level })) || 0"
        @change="
          (e) =>
            +e.target.value
              ? editor.chain().focus().setHeading({ level: +e.target.value }).run()
              : editor.chain().focus().setParagraph().run()
        "
      >
        <option value="0">正文</option>
        <option v-for="i in 3" :key="i" :value="i">标题 {{ i }}</option>
      </select>
      <button
        v-for="[label, Icon, action, mark] in tools"
        :key="label"
        type="button"
        :title="label"
        :aria-label="label"
        :class="[mark, { on: mark && editor.isActive(mark) }]"
        @mousedown.prevent
        @click="run(action)"
      >
        <template v-if="typeof Icon === 'string'">{{ Icon }}</template><component :is="Icon" v-else />
      </button>
      <select aria-label="对齐方式" @change="(e) => editor.chain().focus().setTextAlign(e.target.value).run()">
        <option value="left">居左</option>
        <option value="center">居中</option>
        <option value="right">居右</option>
      </select>
    </div>
    <div class="insert" v-if="tool">
      <strong>{{ tool === 'link' ? '插入链接' : tool === 'cover' ? '选择封面' : '插入图片' }}</strong>
      <t-input v-model="url" clearable placeholder="站内路径或 https://…" @enter="insert" />
      <t-input v-if="tool === 'image'" v-model="alt" placeholder="图片说明（选填）" />
      <t-button size="small" @click="insert">确定</t-button
      ><t-button variant="text" size="small" @click="tool = ''">取消</t-button>
      <div v-if="tool !== 'link'" class="assets">
        <label
          >{{ uploading ? '上传中…' : '上传图片 · 20 MB 内'
          }}<input
            type="file"
            accept="image/png,image/jpeg,image/gif,image/webp"
            hidden
            @change="(e) => upload(e.target.files[0])"
        /></label>
        <button
          v-for="a in assets"
          :key="a.url"
          type="button"
          :title="a.name"
          @click="
            url = a.url;
            insert();
          "
        >
          <img :src="a.url" :alt="a.name" />
        </button>
      </div>
    </div>
    <EditorContent v-show="mode === '编辑'" :editor="editor" class="canvas" />
    <p v-if="mode === 'HTML'" class="source-tip">
      源码可保留原有结构。切换到可视化编辑后再修改正文时，编辑器会重新排版并移除不支持的标签。
    </p>
    <textarea
      v-if="mode === 'HTML'"
      class="source"
      aria-label="HTML 源码"
      :value="modelValue"
      @input="(e) => emit('update:modelValue', e.target.value)"
    />
    <div v-if="mode === '预览'" class="canvas proof">
      <h1>{{ title || '未命名文章' }}</h1>
      <p>{{ summary }}</p>
      <img v-if="imageURL(cover)" class="story-cover" :src="cover" alt="" />
      <div class="story-text" v-html="html" />
    </div>
  </div>
</template>
<style scoped>
.writer {
  border: 1px solid #dbe1eb;
  border-radius: 5px;
  overflow: clip;
  background: white;
}
.modebar,
.toolbar,
.insert,
.assets {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-wrap: wrap;
  padding: 7px 10px;
  border-bottom: 1px solid #e5ebf4;
}
.modebar {
  justify-content: space-between;
  padding: 10px 12px;
  color: #637084;
}
.toolbar {
  background: #f7f9fc;
  position: sticky;
  top: 0;
  z-index: 2;
}
.toolbar button,
.toolbar select {
  height: 29px;
  min-width: 28px;
  border: 0;
  background: none;
  display: grid;
  place-items: center;
  font-size: 15px;
  color: #2b394e;
  cursor: pointer;
  border-radius: 3px;
}
.toolbar select {
  font-size: 13px;
}
.toolbar button:hover,
.toolbar button.on {
  background: #dceaff;
  color: #0052d9;
}
.bold {
  font-weight: 800 !important;
}
.italic {
  font-style: italic;
}
.underline {
  text-decoration: underline;
}
.strike {
  text-decoration: line-through;
}
.insert :deep(.t-input__wrap) {
  flex: 1;
  min-width: 130px;
}
.assets {
  width: 100%;
  max-height: 100px;
  overflow: auto;
  border: 0;
}
.assets label {
  cursor: pointer;
  color: #0052d9;
  font-size: 13px;
}
.assets img {
  width: 60px;
  height: 40px;
  object-fit: contain;
}
.canvas :deep(.tiptap),
.proof,
.source {
  display: block;
  outline: none;
  width: 100%;
  padding: 16px 22px;
  min-height: clamp(260px, 40dvh, 560px);
  cursor: text;
}
.source {
  border: none;
  background: #162337;
  color: #d7e5ff;
  font: 14px/1.65 monospace;
  resize: vertical;
}
.canvas :deep(.tiptap p:first-child:last-child:has(br:only-child)::before) {
  content: '在这里开始写作…';
  color: #92a0b4;
  pointer-events: none;
  float: left;
  height: 0;
}
.proof > h1 {
  font-size: 24px;
  margin: 10px 0;
}
</style>
