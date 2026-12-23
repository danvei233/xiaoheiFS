// Source artwork for the square PNGs. Run from the repository root with sharp.
const fs = require('node:fs')
const sharp = require('sharp')
const symbols = {
  'automation/lightboat': ['0764CF','M4 21h24l-5 6H9z M16 17V4L6 17z M20 8l6 9h-6z'],
  'automation/mofang_cloud':['3054CB','M16 3L28 10 16 17 4 10z M4 10v13l12 6 12-6V10 M16 17v12 M10 7l12 7'],
  'automation/mofang_openapi':['5F4BB8','M4 8h24v18H4z M4 14h24 M9 20h5 M21 20h2 M9 8V5h14v3'],
  'automation/openidc_default':['126780','M4 5h24v9H4z M4 18h24v9H4z M9 9.5h.5 M9 22.5h.5 M16 9.5h7 M16 22.5h7'],
  'automation/xiaohei_proxy':['163866','M6 13l6-6 6 6 M12 7v12a6 6 0 0 0 6 6h7 M26 19l-6 6-6-6 M20 25V13a6 6 0 0 0-6-6H7'],
  'payment/alipay_open':['0077D5','M5 9h22 M8 14h16 M16 5v9 M23 14C19 28 5 30 5 23S13 17 27 25'],
  'payment/ezpay':['077C72','M26 8H6v17h20v-6 M6 8l17-4v4 M28 14H17v6h11z M21 17h.4'],
  'payment/mockpay':['90521F','M11 4h10 M13 4v9L5 25q-1 3 3 3h16q4 0 3-3l-8-12V4 M9 20h14 M14 24h1'],
  'payment/wechatpay_v3':['008A4F','M5 23l1-4A12 10 0 1 1 13 24z M10 14l5 4L26 8'],
  'sms/alisms':['BF550A','M4 7h24v18H4z M4 8l12 10L28 8'],
  'sms/duanxinbao':['006AAB','M5 5h22v17H15l-7 6v-6H5z M10 11h12 M10 16h8'],
  'sms/tencent_sms':['3057BF','M4 8h16v12h-8l-5 4v-4H4z M24 13h4v11h-3v4l-5-4h-5 M9 14h6'],
  'kyc/aliyun_kyc':['B6530A','M16 3l11 4v8q0 9-11 14Q5 24 5 15V7z M11 15l4 4 7-8'],
  'kyc/mangzhu_realname':['087F6E','M3 6h26v20H3z M8 14a3 3 0 1 0 6 0 3 3 0 1 0-6 0 M7 21q4-5 8 0 M20 13h5 M20 18h4'],
  'kyc/tencent_kyc':['255DAB','M5 11V5h6 M21 5h6v6 M5 21v6h6 M21 27h6v-6 M12 12v2 M20 12v2 M11 19q5 6 10 0']
}
async function render() {
 for(const [key,[color,path]] of Object.entries(symbols)){
  const glyph='<svg xmlns="http://www.w3.org/2000/svg" width="144" height="144" viewBox="0 0 40 40"><rect width="40" height="40" fill="#'+color+'"/><path d="'+path+'" transform="translate(4 4)" fill="none" stroke="white" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"/></svg>'
  const dir=(fs.existsSync('backend/plugins')?'backend/':'')+'plugins/'+key
  await sharp(Buffer.from(glyph)).png().toFile(dir+'/icon.png')
 }
}
render().catch(e=>{console.error(e);process.exitCode=1})
