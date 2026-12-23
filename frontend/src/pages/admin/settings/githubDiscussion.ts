// Public feedback uses the reviewer's own GitHub account. Keep the credential
// out of the application HTTP client, request interceptors and server logs.
export async function discussionAPI(token: string, query: string, variables: Record<string, unknown>) {
  if (!window.isSecureContext) throw Error('请使用 HTTPS 打开管理台');
  const response = await fetch('https://api.github.com/graphql', {
    method: 'POST',
    redirect: 'error',
    credentials: 'omit',
    referrerPolicy: 'no-referrer',
    cache: 'no-store',
    headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + token },
    body: JSON.stringify({ query, variables }),
  });
  if (!response.ok) throw Error('请检查 GitHub 授权与讨论区权限');
  const data = await response.json();
  if (data.errors?.length || !data.data) throw Error('GitHub 未接受请求，请检查讨论权限和帖子状态');
  return data.data;
}
const read = `query($number:Int!, $cursor:String){
 viewer{login databaseId}
 repository(owner:"XiaoheiCloud",name:"xiaoheiFS-Registry"){
 discussion(number:$number){id locked comments(first:50,after:$cursor){
 pageInfo{hasNextPage endCursor} nodes{id url author{login} body isMinimized}
 }}}}`;
export async function findThread(token: string, number: number, target: string, rating: boolean) {
  let cursor = null;
  for (;;) {
    const { repository, viewer } = await discussionAPI(token, read, { number, cursor });
    const thread = repository?.discussion;
    if (!thread || thread.locked) throw Error('讨论暂不可用或已锁定');
    if (rating && viewer.databaseId === 122994609) throw Error('维护者不能给自己的插件评分，可改为发表讨论');
    const found = thread.comments.nodes.find(
      (n: any) =>
        !n.isMinimized &&
        (target
          ? n.url === target
          : rating && n.author?.login === viewer.login && /^\/rate [1-5](?:\r?\n|$)/.test(n.body)),
    );
    const page = thread.comments.pageInfo;
    if (found || (!rating && !target) || !page.hasNextPage) {
      if (target && !found) throw Error('原评论已删除或不可见');
      return { id: thread.id, viewer: viewer.login, parent: found?.id };
    }
    cursor = page.endCursor;
  }
}
export async function publish(token: string, thread: { id: string; parent?: string }, body: string, reply: boolean) {
  const edit = !!thread.parent && !reply;
  const query = edit
    ? `mutation($input:UpdateDiscussionCommentInput!){updateDiscussionComment(input:$input){comment{url author{login} updatedAt}}}`
    : `mutation($input:AddDiscussionCommentInput!){addDiscussionComment(input:$input){comment{url author{login} updatedAt}}}`;
  const input = edit ? { commentId: thread.parent, body } : { discussionId: thread.id, body, replyToId: thread.parent };
  const data = await discussionAPI(token, query, { input });
  return (data.addDiscussionComment || data.updateDiscussionComment).comment;
}
