type Turn = { role: string; content: string; draft?: { location: string } };
const ownership = /(?:我(?:们)?(?:现在|目前|就|已经|刚)?(?:住(?:在)?|搬(?:到|进|去))|我(?:们)?的?(?:宿舍|寝室)(?:现在)?(?:位于|地址是|在|是)?)[：: ]*/u;
const otherOrUncertain = /同学|朋友|同事|别人|室友说|他说|她说|代报|帮人|以前|原来|之前|曾经|不住|没住|不在|不是|假如|假设|如果|比如|例如|举例|[“”「」]/u;
const room = '(?:[A-Za-z]?\\d{2,5}[A-Za-z]?)(?:房间|寝室|宿舍|室|房)?';
const building = '(?:[\\p{Script=Han}A-Za-z0-9· -]{0,30}?(?:号宿舍楼|号公寓|号楼|栋|幢|楼|舍|公寓|园|苑|区|座))';
const address = new RegExp('^(' + building + '[\\s-]*(?:[东西南北]区\\s*)?(?:[一二三四五六七八九十0-9]+[楼层]\\s*)?' + room + ')(?![A-Za-z0-9栋幢楼座区园苑])', 'u');
const entireAddress = new RegExp('^(?:在|是)?(' + building + '[\\s-]*' + room + ')[。！! ]*$', 'u');
const personalDorm = /我(?:们)?的?(?:宿舍|寝室)/u;

export function dormCandidate(turns: Turn[], assistantIndex: number): string | undefined {
 const user = turns[assistantIndex - 1];
 if (user?.role !== 'user') return;
 const text = user.content.trim();
 if (otherOrUncertain.test(text)) return;
 const own = ownership.exec(text);
 if (own) {
  const tail = text.slice(own.index + own[0].length).trim();
  const here = address.exec(tail) ?? (/^[^，,。；;]{0,32}[，,。；;]\s*(?:我的)?(?:地址|地点|位置)(?:在|是|为)?[：: ]*/u.test(tail)
   ? address.exec(tail.replace(/^[^，,。；;]{0,32}[，,。；;]\s*(?:我的)?(?:地址|地点|位置)(?:在|是|为)?[：: ]*/u, '')) : null);
  const value = here?.[1];
  const relativeRoom = /^(?:的)?(?:对面|楼上|楼下)/u;
  if (here && relativeRoom.test(here.input.slice(here[0].length).trimStart())) return;
  if (value && !/或|还是|隔壁|旁边/.test(tail)) return value.trim();
  const draftLocation = turns[assistantIndex]?.draft?.location.trim();
  if (draftLocation && /\d/.test(draftLocation) && tail.startsWith(draftLocation) && !relativeRoom.test(tail.slice(draftLocation.length).trimStart()) && !/或|还是|隔壁|旁边/.test(tail)) return draftLocation;
 }
 const prior = turns[assistantIndex - 3], prompt = turns[assistantIndex - 2];
 if (prior?.role === 'user' && prompt?.role === 'assistant' && personalDorm.test(prior.content)
     && !otherOrUncertain.test(prior.content) && /哪栋|哪个房间|几号楼|具体位置|楼栋|房间号|具体地址/.test(prompt.content)) {
  return entireAddress.exec(text)?.[1]?.trim();
 }
}

// Only request a prior submitted address for an unambiguous personal report.
export function isOwnDormReport(text: string): boolean {
 return /^(?:帮我报修[，,：: ]*)?我(?:们)?的?(?:宿舍|寝室)/u.test(text.trim())
  && !otherOrUncertain.test(text) && !/隔壁|旁边|楼下|楼上|对面|公共|楼道|走廊|还是|或者/.test(text);
}

// Restore a saved dorm in an older empty draft for a simple, standalone report.
export function isImplicitDormReport(text: string): boolean {
 return /^(?:(?:帮我报修|我要报修|报修一下)[ ，,：:]*)?(?:宿舍|寝室)[里的 ，,：:]*(?:水龙头|洗手池|卫生间|厕所|水管|热水器|淋浴器|花洒|洗衣机|空调|灯具|灯|插座|门锁|窗户|网络|天花板)?(?:下面|上面|里面|一直|又|在|开始|突然|有点|好像)*(?:漏水|渗水|积水|坏了|不亮|不制冷|不制热|不出热水|没热水|不通电|没电|停电|断电|跳闸|没反应|闪烁|打不开|断网|冒烟|漏电|松动)(?:了|严重|怎么办|咋办|帮我报修|请帮我报修|[，,。！!？? ])*$/u.test(text.trim());
}
