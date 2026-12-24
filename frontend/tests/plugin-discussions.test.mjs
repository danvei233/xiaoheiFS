import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { runInNewContext } from 'node:vm';
import ts from 'typescript';

function client(secure=true) {
  const src=readFileSync('src/pages/admin/settings/githubDiscussion.ts','utf8');
  const {outputText}=ts.transpileModule(src,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022}});
  const calls=[],exports={};
  const fetch=async(url,options)=>{
    assert.equal(url,'https://api.github.com/graphql');
    assert.equal(options.credentials,'omit');
    assert.equal(options.redirect,'error');
    assert.equal(options.headers.Authorization,'Bearer test-only');
    const {query,variables}=JSON.parse(options.body);
    calls.push(variables);
    const thread={id:'thread',comments:{nodes:[{author:{login:'alice'},id:'r1',url:'u',body:'/rate 4\nold'}],pageInfo:{hasNextPage:false}}};
    const comment={url:'u'};
    return {ok:true,json:async()=>({data:query.includes('query(')?{viewer:{login:'alice'},repository:{discussion:thread}}:
      query.includes('UpdateDiscussionCommentInput')?{updateDiscussionComment:{comment}}:{addDiscussionComment:{comment}}})};
  };
  runInNewContext(outputText,{exports,window:{isSecureContext:secure},fetch});
  return {...exports,calls};
}
test('public discussions add, reply and edit one existing rating on the matching thread',async()=>{
  const c=client();
  for(const [target,rating,input] of [['',false,{discussionId:'thread'}],['u',false,{discussionId:'thread',replyToId:'r1'}],['',true,{commentId:'r1'}]]){
    const thread=await c.findThread('test-only',6,target,rating);
    await c.publish('test-only',thread,'test',!!target);
    assert.deepEqual(c.calls.at(-1).input,{...input,body:'test'});
  }
  await assert.rejects(c.findThread('test-only',6,'deleted',false));
});
test('plain HTTP cannot send a personal token',async()=>{
  const c=client(false);
  await assert.rejects(c.findThread('test-only',6,'',false));
  assert.equal(c.calls.length,0);
});

test('review media only renders GitHub attachments and this site’s uploader output inline',()=>{
  const src=readFileSync('src/pages/admin/settings/reviewMedia.ts','utf8');
  const {outputText}=ts.transpileModule(src,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022}});
  const exports={};
  runInNewContext(outputText,{exports,URL});
  const origin='https://example.invalid';
  const attachment='https://github.com/user-attachments/assets/12345678-1234-1234-1234-123456789abc';
  const path='/uploads/20261224/021004_123abcdef456.jpg';
  const parts=exports.fragments('hello\n<img src="'+attachment+'" onerror="unsafe" />\n![test]('+origin+path+')',origin);
  assert.equal(parts[0].text,'hello\n');
  assert.equal(parts[1].image,attachment);
  assert.equal(parts[3].image,origin+path);
  const stranger='https://outside.invalid'+path;
  assert.equal(exports.fragments('![]('+stranger+')',origin)[0].external,stranger);
  for(const src of ['javascript:alert(1)','https://example.invalid.evil/pixel','https://github.com/login','data:text/html,test']){
    const text='<img src="'+src+'"/>';
    assert.equal(exports.fragments(text,origin)[0].text,text);
  }
});

test('maintainer stars stay visible in filters but do not change community averages',()=>{
  const src=readFileSync('src/pages/admin/settings/market.ts','utf8');
  const {outputText}=ts.transpileModule(src,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022}});
  const exports={};
  runInNewContext(outputText,{exports});
  const maintainer={owner_stars:1,stars:0};
  assert.equal(exports.displayedStars(maintainer),1);
  assert.equal(exports.displayedStars({stars:0}),0);
  assert.equal(exports.rating([maintainer]),'暂无社区评分');
  assert.equal(exports.rating([maintainer,{stars:5}]),'5.0 分 · 1 人');
});

test('plugin introduction resolves images from the selected release without fetching arbitrary URLs',()=>{
  const src=readFileSync('src/pages/admin/settings/readmeImage.ts','utf8');
  const {outputText}=ts.transpileModule(src,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022}});
  const exports={};
  runInNewContext(outputText,{exports,URL});
  const repo='https://github.com/org/repo',commit='a'.repeat(40);
  const root='https://raw.githubusercontent.com/org/repo/'+commit+'/';
  const resolve=src=>exports.readmeImage(src,repo,commit,'payment','alipay_open');
  assert.equal(resolve('./images/screen 1.jpg'),root+'plugins/payment/alipay_open/images/screen%201.jpg');
  assert.equal(resolve('/docs/example.png'),root+'docs/example.png');
  assert.equal(resolve('../../../guide/image.webp'),root+'guide/image.webp');
  assert.equal(resolve(repo+'/blob/'+commit+'/docs/example.png?raw=true'),root+'docs/example.png');
  const upload='https://github.com/user-attachments/assets/10000000-0000-0000-0000-000000000001';
  assert.equal(resolve(upload),upload);
  for(const path of ['http://localhost/a.png','//evil.test/a.png','https://example.com/a.png','javascript:alert(1)','data:image/png;base64,ABC','../../../../a.png','script.svg','https://raw.githubusercontent.com/org/other/main/x.png'])
    assert.equal(resolve(path),'',path);
});
