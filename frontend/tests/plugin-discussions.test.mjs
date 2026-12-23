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
