// 生成 server/content/content.json 与资料库 Markdown。
// 用法：node tools/gen-content.mjs
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const contentDir = path.join(root, 'server', 'content');
const libDir = path.join(contentDir, 'library');
fs.mkdirSync(libDir, { recursive: true });

const SITE = {
  name: '非正常学习',
  slogan: '把不会的，变成会的',
  countdown: '2027-06-07',
  icp: '示例站点 · 仅供学习演示',
};

const NAV = [
  { key: 'home', label: '首页', to: '/' },
  { key: 'grade1', label: '高一', to: '/c/grade1' },
  { key: 'grade2', label: '高二', to: '/c/grade2' },
  { key: 'grade3', label: '高三', to: '/c/grade3' },
  { key: 'gaokao', label: '高考专题', to: '/c/gaokao' },
  { key: 'tools', label: '学科工具', to: '/tools' },
];

const SUBJECTS = [
  {
    id: 'chinese', name: '语文知识', icon: 'tag', color: ['#ff5f7e', '#ff5f7e'],
    intro: '文言、古诗、阅读与写作，把零散的语文知识串成体系。',
    topics: [
      ['文言文阅读', 'wenyan'], ['古诗鉴赏', 'gushi'], ['现代文阅读', 'xiandai'],
      ['语言文字运用', 'yuyan'], ['名著阅读', 'mingzhu'], ['作文素材', 'zuowen'],
      ['写作技巧', 'xiezuo'], ['文学常识', 'changshi'], ['高考真题', 'gaokao'],
    ],
  },
  {
    id: 'math', name: '数学知识', icon: 'sigma', color: ['#21b6a8', '#21b6a8'],
    intro: '从集合到导数，用题型和模型把高中数学算明白。',
    topics: [
      ['集合与函数', 'jihe'], ['立体几何', 'liti'], ['解析几何', 'jiexi'],
      ['数列', 'shulie'], ['导数', 'daoshu'], ['三角函数', 'sanjiao'],
      ['统计概率', 'tongji'], ['解题技巧', 'jiqiao'], ['公式定理', 'gongshi'], ['高考真题', 'gaokao'],
    ],
  },
  {
    id: 'physics', name: '物理知识', icon: 'atom', color: ['#f59a2b', '#f59a2b'],
    intro: '模型、受力、能量与场，物理提分靠的是图景。',
    topics: [
      ['力学', 'lixue'], ['电磁学', 'dianci'], ['热学', 'rexue'], ['光学', 'guangxue'],
      ['原子物理', 'yuanzi'], ['实验探究', 'shiyan'], ['知识点总结', 'zongjie'],
      ['解题方法', 'fangfa'], ['易错题', 'yicuoti'], ['高考真题', 'gaokao'],
    ],
    extra: [
      ['牛顿三定律', 'niudun', '📕'], ['匀变速直线运动', 'yunbian', ''], ['圆周运动', 'yuanzhou', ''],
      ['动量与能量', 'dongliang', '📖'], ['平抛运动', 'pingpao', ''], ['电磁感应', 'ganying', '🔥'],
    ],
  },
  {
    id: 'chemistry', name: '化学知识', icon: 'flask', color: ['#34b96a', '#34b96a'],
    intro: '反应原理、结构与有机，化学靠实验与规律双向验证。',
    topics: [
      ['化学反应原理', 'fanying'], ['物质结构与性质', 'jiegou'], ['有机化学', 'youji'],
      ['实验探究', 'shiyan'], ['元素周期表', 'zhouqi'], ['化学计算', 'jisuan'],
      ['推断题技巧', 'tuiduan'], ['化学方程式', 'fangcheng'], ['高考真题', 'gaokao'],
    ],
  },
  {
    id: 'biology', name: '生物知识', icon: 'dna', color: ['#3d9bf0', '#3d9bf0'],
    intro: '细胞、遗传、稳态与生态，生物是理科里的“背多分”。',
    topics: [
      ['细胞与分子', 'xibao'], ['遗传与进化', 'yichuan'], ['稳态与调节', 'wentai'],
      ['生物与环境', 'huanjing'], ['实验设计', 'shiyan'], ['图表分析', 'tubiao'],
      ['必修拓展', 'bixiu'], ['高考真题', 'gaokao'],
    ],
    extra: [
      ['光合作用', 'guanghe', '📕'], ['基因表达', 'jiyin', ''], ['生态系统', 'shengtai', ''],
      ['细胞呼吸', 'huxi', '📖'], ['生物进化', 'jinhua', ''], ['群落演替', 'qunluo', ''],
      ['遗传规律', 'yichuan-guilv', ''], ['实验设计', 'shiyan-hot', '🔥'],
    ],
  },
  {
    id: 'english', name: '英语知识', icon: 'book', color: ['#8f7bf5', '#8f7bf5'],
    intro: '词汇、语法到读写，英语的分数藏在日复一日里。',
    topics: [
      ['词汇积累', 'cihui'], ['语法详解', 'yufa'], ['完形填空', 'wanxing'], ['阅读理解', 'yuedu'],
      ['七选五', 'qixuanwu'], ['书面表达', 'shumian'], ['听力训练', 'tingli'],
      ['短文改错', 'gaiou'], ['高级短语', 'duanyu'], ['高考真题', 'gaokao'],
    ],
  },
  {
    id: 'politics', name: '政治知识', icon: 'scale', color: ['#e05a6a', '#e05a6a'],
    intro: '时政与教材双线，答题要的是术语与层次。',
    topics: [
      ['经济生活', 'jingji'], ['政治生活', 'zhengzhi'], ['文化生活', 'wenhua'],
      ['生活与哲学', 'zhexue'], ['时政热点', 'shizheng'], ['主观题模板', 'moban'],
      ['选择题技巧', 'xuanze'], ['高考真题', 'gaokao'],
    ],
  },
  {
    id: 'history', name: '历史知识', icon: 'scroll', color: ['#c9922e', '#c9922e'],
    intro: '时间轴 + 史料 = 历史题的满分路径。',
    topics: [
      ['中国古代史', 'zhongguo-gudai'], ['中国近现代史', 'zhongguo-jindai'], ['世界古代史', 'shijie-gudai'],
      ['世界近现代史', 'shijie-jindai'], ['史料分析', 'shiliao'], ['时空坐标', 'shikong'],
      ['高频考点', 'kaodian'], ['高考真题', 'gaokao'],
    ],
  },
  {
    id: 'geography', name: '地理知识', icon: 'globe', color: ['#1fa9a0', '#1fa9a0'],
    intro: '看图、析因、定区位，地理是文综的得分快车道。',
    topics: [
      ['地球运动', 'diqiu'], ['大气与水', 'daqi'], ['地貌与地质', 'dimao'],
      ['人口与城市', 'renkou'], ['产业区位', 'chanye'], ['区域地理', 'quyu'],
      ['读图技巧', 'dutu'], ['高考真题', 'gaokao'],
    ],
  },
  {
    id: 'method', name: '学习方法', icon: 'bulb', color: ['#5b7bf0', '#5b7bf0'],
    intro: '方法比努力更重要：时间、错题、记忆与心态。',
    topics: [
      ['时间管理', 'shijian'], ['错题本方法', 'cuoti'], ['记忆曲线', 'jiyi'],
      ['番茄工作法', 'fanqie'], ['考试策略', 'celue'], ['心态调整', 'xintai'], ['效率工具', 'gongju'],
    ],
  },
];

const META = {
  chinese: {
    briefs: [
      '从设问出发回看文本，把{{name}}的答题路径拆成可复用的三步。',
      '精讲{{name}}的高频考法，配原文片段与标准答案对照。',
      '{{name}}不是靠感觉：先把题型归类，再练答案结构。',
    ],
    points: [
      '先读题干，圈出“赏析 / 概括 / 作用 / 含义”等设问关键词，再带问题回读文本。',
      '建立自己的素材或实词词库，每天复习 10 条，比一次性背 100 条有效。',
      '主观题分点作答，做到“术语 + 原文依据 + 分析”三件套齐全。',
      '限时训练结束后必须复盘失分点，把同类题的答题模板固定下来。',
      '把{{name}}与近三年高考真题对照，归纳命题角度的变化。',
    ],
  },
  math: {
    briefs: [
      '用“条件—目标—桥梁”三问拆解{{name}}，建立可迁移的解题模型。',
      '{{name}}的核心不是公式记忆，而是把图形、代数与分类讨论连起来。',
      '从一道母题出发，延伸到{{name}}的典型变式与易错点。',
    ],
    points: [
      '先画图、先列条件，把文字语言翻译成符号语言，再动手计算。',
      '分类讨论要写清“为什么分类、分类标准是什么、每类结果如何合并”。',
      '计算过程保留中间步骤，检查量纲、范围与端点，避免会而不对。',
      '整理{{name}}的三类母题及变式，每类至少手写两遍完整过程。',
      '错题按“知识漏洞 / 方法缺失 / 计算失误”三类归档，针对性补漏。',
    ],
  },
  physics: {
    briefs: [
      '把{{name}}画成受力图或过程图，再列方程——物理题的通用起点。',
      '用模型法讲透{{name}}：对象、过程、状态量与守恒量。',
      '{{name}}高频失分点集中在过程拆分与方向判断，本节逐一拆解。',
    ],
    points: [
      '先确定研究对象与参考系，再按“重力 → 弹力 → 摩擦力 → 其他力”的顺序画受力图。',
      '把复杂过程拆成若干阶段，标出每个阶段的初末状态与已知量。',
      '优先考虑能量与动量关系，能避开中间过程时不要硬算加速度。',
      '结果必须带回原方程检验符号与数量级，必要时用量纲分析排查。',
      '把{{name}}的典型模型整理成图卡，考前只看图与关键方程。',
    ],
  },
  chemistry: {
    briefs: [
      '从微观结构到宏观现象，打通{{name}}的因果链。',
      '{{name}}的得分点是方程式与实验现象，先记准再谈技巧。',
      '用“结构决定性质”的主线串起{{name}}的常考点。',
    ],
    points: [
      '方程式必须配平并标注条件、状态符号，离子方程式注意拆分规则。',
      '实验题按“目的—原理—装置—操作—现象—结论”六步审题。',
      '计算题先写守恒关系（质量、电荷、电子得失），再代数据。',
      '把{{name}}的易混概念做成对比表，用一句话说清差别。',
      '整理常见物质的颜色、气味、溶解性与特征反应，形成条件反射。',
    ],
  },
  biology: {
    briefs: [
      '用概念图梳理{{name}}，把零散名词连成过程与调控网络。',
      '{{name}}重在理解过程与因果关系，配图记忆效率最高。',
      '从教材原句出发，讲清{{name}}的答题术语与常见设问。',
    ],
    points: [
      '先搭概念框架，再填细节：结构 → 功能 → 过程 → 调控 → 意义。',
      '实验设计题写清自变量、因变量、无关变量与对照设置。',
      '图表题先看横纵坐标与单位，再描述趋势，最后解释原因。',
      '答题使用教材术语，避免口语化表达导致扣分。',
      '把{{name}}与生产生活实例关联，理解比死记更牢。',
    ],
  },
  english: {
    briefs: [
      '用“词—句—篇”三层法练{{name}}，把输入转成输出能力。',
      '{{name}}的提分关键在于限时训练 + 错误类型统计。',
      '从真题语料出发，拆解{{name}}的解题步骤与常见陷阱。',
    ],
    points: [
      '每天固定 15 分钟输入（听或读），保持语感比突击更有效。',
      '生词按“词根词缀 + 例句 + 搭配”记录，避免只记中文释义。',
      '做完题统计错误类型：词汇、语法、逻辑、粗心，分别对症。',
      '写作先列提纲再落笔，注意要点齐全、连接词与高级句式。',
      '把{{name}}的高频表达整理成 10 个可复用句型，反复默写。',
    ],
  },
  politics: {
    briefs: [
      '用“教材术语 + 时政材料 + 逻辑层次”三要素组织{{name}}的答案。',
      '{{name}}的复习主线是知识框架与时政热点的双向对应。',
      '从设问类型切入，讲清{{name}}的答题模板与踩分点。',
    ],
    points: [
      '先背框架再填内容：单元—课—框—目四层结构要能默写。',
      '主观题按“原理 + 材料 + 结论”组织，分点标序号。',
      '时政热点准备 3 个角度：是什么、为什么、怎么办。',
      '选择题先排错再择优，注意绝对化表述与主体错位。',
      '把{{name}}与当年重大会议、政策表述对应起来。',
    ],
  },
  history: {
    briefs: [
      '用时间轴与阶段特征锁定{{name}}，让史料题有处落脚。',
      '{{name}}的关键是“背景—过程—影响”的因果链。',
      '从史料实证出发，训练{{name}}的信息提取与比较能力。',
    ],
    points: [
      '先画时间轴，标出阶段划分与关键事件，形成时空坐标。',
      '史料题先判断史料类型与立场，再提取信息，最后结合所学。',
      '影响类设问从政治、经济、思想文化、国际关系多维展开。',
      '比较题先列比较项，再逐项对照，避免写成两段流水账。',
      '把{{name}}的阶段特征压缩成三句话，考前反复复述。',
    ],
  },
  geography: {
    briefs: [
      '看图先定位、再析因、后评价，{{name}}的解题路径非常固定。',
      '{{name}}重在原理迁移：把自然与人文要素放进同一张图。',
      '用“位置—要素—过程—影响”四步法讲透{{name}}。',
    ],
    points: [
      '读图先看图名、图例、经纬度与等值线数值，再提取要素。',
      '自然地理抓原理（地球运动、大气、水、地貌），人文地理抓区位。',
      '区位分析从自然、社会经济、技术、环境四方面分点作答。',
      '注意区域尺度差异，大尺度看规律，小尺度看特殊性。',
      '把{{name}}的典型区域案例整理成一页纸，图与结论配对记。',
    ],
  },
  method: {
    briefs: [
      '把{{name}}落成每天可执行的动作，而不是一句口号。',
      '{{name}}的底层逻辑是降低启动成本 + 及时反馈。',
      '用可量化的方式管理{{name}}，让进步看得见。',
    ],
    points: [
      '把大目标拆成 25 分钟能完成的小任务，先开始再优化。',
      '每天固定时段复盘：完成了什么、卡在哪里、明天先做什么。',
      '记录真实投入时间，而不是“坐在书桌前的时间”。',
      '用间隔重复对抗遗忘，第 1、2、4、7、15 天各复习一次。',
      '把{{name}}写进日程表，用工具约束而不是靠意志力。',
    ],
  },
};

const TOPIC_BRIEF = {
  'chinese-wenyan': '实词、虚词、句式、翻译四条线，逐句拆解文言文阅读的提分路径。',
  'chinese-gushi': '意象、手法、情感三层拆解，配 20 首高频古诗的鉴赏模板。',
  'math-daoshu': '从切线到单调性、极值、恒成立，导数大题的固定套路一次讲透。',
  'math-liti': '空间向量法与几何法双线并行，专治立体几何“看得见算不出”。',
  'physics-lixue': '受力分析、运动学与牛顿定律的组合拳，力学板块的地基。',
  'physics-dianci': '电场、磁场、电磁感应一张图串起来，掌握“场—力—能”的转换。',
  'physics-niudun': '牛顿三定律不是背条文，而是三把解题钥匙。',
  'biology-xibao': '细胞结构、物质运输与酶促反应，生物得分的第一块拼图。',
  'biology-yichuan-guilv': '分离定律与自由组合定律的题型全解，概率计算不再靠猜。',
  'english-cihui': '高频词 + 熟词僻义 + 构词法，30 天把词汇量变成分数。',
  'chemistry-fangcheng': '必背方程式清单与配平技巧，化学大题的第一道门槛。',
  'method-fanqie': '25 分钟专注 + 5 分钟休息，把注意力当成肌肉来训练。',
};

const VIDEO_POOL = [
  { file: 'video-sintel.mp4', duration: 52 },
  { file: 'video-jellyfish.mp4', duration: 10 },
  { file: 'video-bunny.mp4', duration: 10 },
  { file: 'video-flower.mp4', duration: 5 },
];

const GRADE_OVERRIDE = {
  '集合与函数': ['grade1'],
  '导数': ['grade2', 'grade3', 'gaokao'],
  '名著阅读': ['grade1', 'grade2'],
  '立体几何': ['grade1', 'grade2'],
  '数列': ['grade2', 'grade3'],
  '电磁感应': ['grade2', 'grade3', 'gaokao'],
  '光合作用': ['grade1'],
  '遗传规律': ['grade2', 'grade3'],
};

const topics = [];
const subjectOut = [];
let seed = 0;

for (const sub of SUBJECTS) {
  const mainIds = [];
  const extraIds = [];
  const color = sub.color;

  const push = (name, slug, icon, featured) => {
    const id = `${sub.id}-${slug}`;
    const v = VIDEO_POOL[seed % VIDEO_POOL.length];
    const meta = META[sub.id];
    const brief = TOPIC_BRIEF[id] || meta.briefs[seed % meta.briefs.length].replaceAll('{{name}}', name);
    // 轮转要点顺序，避免同一学科下每个知识点内容完全一致
    const rotated = meta.points.map((_, i) => meta.points[(i + seed) % meta.points.length]);
    const points = rotated.slice(0, 4).map((p) => p.replaceAll('{{name}}', name));
    const grades = GRADE_OVERRIDE[name] || ['grade1', 'grade2', 'grade3', 'gaokao'];
    const t = {
      id, subject: sub.id, name,
      icon: icon || '',
      featured: !!featured,
      hot: name === '高考真题' || icon === '🔥',
      grades,
      brief,
      points,
      video: `/media/${v.file}`,
      duration: v.duration,
      views: 3200 + ((seed * 977) % 21000),
      order: seed,
    };
    seed += 1;
    topics.push(t);
    return id;
  };

  for (const [name, slug] of sub.topics) mainIds.push(push(name, slug));
  for (const [name, slug, icon] of sub.extra || []) extraIds.push(push(name, slug, icon, true));

  subjectOut.push({
    id: sub.id, name: sub.name, icon: sub.icon,
    color, intro: sub.intro, topics: mainIds, extra: extraIds,
  });
}

const ADS = [
  {
    id: 'ad-force', title: '受力分析', subtitle: '专题突破', tagColor: '#e5484d',
    video: '/media/video-jellyfish.mp4', poster: '/media/poster-force.svg',
    link: '/topic/physics-lixue', side: 'left', subject: 'physics',
  },
  {
    id: 'ad-circuit', title: '电路分析', subtitle: '方法精讲', tagColor: '#b45bff',
    video: '/media/video-sintel.mp4', poster: '/media/poster-circuit.svg',
    link: '/topic/physics-dianci', side: 'right', subject: 'physics',
  },
  {
    id: 'ad-cell', title: '细胞结构', subtitle: '图解速记', tagColor: '#1fb6a6',
    video: '/media/video-flower.mp4', poster: '/media/poster-cell.svg',
    link: '/topic/biology-xibao', side: 'left', subject: 'biology',
  },
  {
    id: 'ad-dna', title: '遗传规律', subtitle: '解题技巧', tagColor: '#e0539a',
    video: '/media/video-bunny.mp4', poster: '/media/poster-dna.svg',
    link: '/topic/biology-yichuan-guilv', side: 'right', subject: 'biology',
  },
];

const QUIZZES = [
  // 数学
  { id: 'q-math-1', subject: 'math', topic: 'math-jihe', stem: '已知集合 A={1,2,3}，B={2,3,4}，则 A∩B=？', options: ['{1,2}', '{2,3}', '{3,4}', '{1,4}'], answer: 1, explain: '交集取两个集合共有的元素，只有 2 和 3。' },
  { id: 'q-math-2', subject: 'math', topic: 'math-shulie', stem: '等差数列中 a₁=2，公差 d=3，则 a₁₀=？', options: ['27', '29', '32', '30'], answer: 1, explain: 'a₁₀ = a₁ + 9d = 2 + 27 = 29。' },
  { id: 'q-math-3', subject: 'math', topic: 'math-jihe', stem: '函数 f(x)=x²-4x+3 的最小值为？', options: ['-2', '-1', '0', '3'], answer: 1, explain: '配方得 (x-2)²-1，故最小值为 -1。' },
  { id: 'q-math-4', subject: 'math', topic: 'math-sanjiao', stem: 'sin30° + cos60° 的值是？', options: ['0', '1/2', '1', '√3/2'], answer: 2, explain: 'sin30°=1/2，cos60°=1/2，相加为 1。' },
  { id: 'q-math-5', subject: 'math', topic: 'math-jiexi', stem: '抛物线 y²=4x 的焦点坐标是？', options: ['(0,1)', '(1,0)', '(2,0)', '(0,2)'], answer: 1, explain: 'y²=2px 中 2p=4，p=2，焦点为 (p/2,0)=(1,0)。' },
  // 物理
  { id: 'q-phy-1', subject: 'physics', topic: 'physics-lixue', stem: '质量为 2kg 的物体受到 4N 的合外力，其加速度为？', options: ['0.5 m/s²', '2 m/s²', '4 m/s²', '8 m/s²'], answer: 1, explain: '由牛顿第二定律 a=F/m=4/2=2 m/s²。' },
  { id: 'q-phy-2', subject: 'physics', topic: 'physics-pingpao', stem: '平抛运动在水平方向上的分运动是？', options: ['匀加速直线运动', '匀速直线运动', '自由落体运动', '匀速圆周运动'], answer: 1, explain: '平抛水平方向不受力，做匀速直线运动。' },
  { id: 'q-phy-3', subject: 'physics', topic: 'physics-ganying', stem: '判断感应电流方向所依据的定律是？', options: ['安培定则', '楞次定律', '欧姆定律', '库仑定律'], answer: 1, explain: '感应电流方向由楞次定律判断：阻碍磁通量的变化。' },
  { id: 'q-phy-4', subject: 'physics', topic: 'physics-yuanzhou', stem: '匀速圆周运动中，向心力的方向始终？', options: ['沿速度方向', '背离圆心', '指向圆心', '与速度垂直且指向外侧'], answer: 2, explain: '向心力始终指向圆心，只改变速度方向。' },
  { id: 'q-phy-5', subject: 'physics', topic: 'physics-guangxue', stem: '光在真空中的传播速度约为？', options: ['3×10⁶ m/s', '3×10⁷ m/s', '3×10⁸ m/s', '3×10⁹ m/s'], answer: 2, explain: '真空中光速 c≈3.0×10⁸ m/s。' },
  // 化学
  { id: 'q-chem-1', subject: 'chemistry', topic: 'chemistry-zhouqi', stem: '元素周期表中第 17 族元素被称为？', options: ['碱金属', '卤族元素', '稀有气体', '过渡元素'], answer: 1, explain: '第 17 族（ⅦA）为卤族元素，最外层 7 个电子。' },
  { id: 'q-chem-2', subject: 'chemistry', topic: 'chemistry-youji', stem: '有机物中碳原子通常形成的共价键数目是？', options: ['2', '3', '4', '5'], answer: 2, explain: '碳有 4 个价电子，通常形成 4 个共价键。' },
  { id: 'q-chem-3', subject: 'chemistry', topic: 'chemistry-fanying', stem: '酸碱中和反应的产物一般是？', options: ['盐和水', '酸和碱', '盐和氢气', '氧化物和水'], answer: 0, explain: 'H⁺ + OH⁻ → H₂O，同时生成盐。' },
  { id: 'q-chem-4', subject: 'chemistry', topic: 'chemistry-shiyan', stem: '电解水实验中，与电源正极相连的电极产生？', options: ['氢气', '氧气', '氯气', '二氧化碳'], answer: 1, explain: '正极发生氧化反应生成氧气，体积比约为 1:2。' },
  { id: 'q-chem-5', subject: 'chemistry', topic: 'chemistry-jisuan', stem: '摩尔质量的单位是？', options: ['g', 'mol', 'g/mol', 'mol/L'], answer: 2, explain: '摩尔质量表示 1 mol 物质的质量，单位为 g/mol。' },
  // 生物
  { id: 'q-bio-1', subject: 'biology', topic: 'biology-huxi', stem: '有氧呼吸的主要场所是？', options: ['细胞质基质', '线粒体', '叶绿体', '核糖体'], answer: 1, explain: '有氧呼吸第二、三阶段在线粒体中进行。' },
  { id: 'q-bio-2', subject: 'biology', topic: 'biology-guanghe', stem: '光合作用释放的氧气来自？', options: ['二氧化碳', '水', '葡萄糖', 'ATP'], answer: 1, explain: '光反应中水光解产生氧气，同位素标记实验已证明。' },
  { id: 'q-bio-3', subject: 'biology', topic: 'biology-yichuan', stem: 'DNA 双螺旋结构模型的提出者是？', options: ['孟德尔', '摩尔根', '沃森和克里克', '达尔文'], answer: 2, explain: '1953 年沃森与克里克提出 DNA 双螺旋结构模型。' },
  { id: 'q-bio-4', subject: 'biology', topic: 'biology-yichuan', stem: '基因是有遗传效应的 DNA 片段，其基本组成单位是？', options: ['氨基酸', '脱氧核苷酸', '核糖核苷酸', '葡萄糖'], answer: 1, explain: '基因的基本单位是脱氧核苷酸。' },
  { id: 'q-bio-5', subject: 'biology', topic: 'biology-shengtai', stem: '生态系统能量流动的特点是？', options: ['循环流动、逐级递增', '单向流动、逐级递减', '双向流动、保持恒定', '随机流动、无规律'], answer: 1, explain: '能量沿食物链单向流动，逐级递减，传递效率约 10%~20%。' },
  // 英语
  { id: 'q-eng-1', subject: 'english', topic: 'english-cihui', stem: 'He ___ to school every day.', options: ['go', 'goes', 'going', 'gone'], answer: 1, explain: '一般现在时第三人称单数，动词加 -es。' },
  { id: 'q-eng-2', subject: 'english', topic: 'english-yufa', stem: 'The past participle of "write" is ___.', options: ['wrote', 'writed', 'written', 'writing'], answer: 2, explain: 'write - wrote - written。' },
  { id: 'q-eng-3', subject: 'english', topic: 'english-yufa', stem: 'Not only the students but also the teacher ___ present at the meeting.', options: ['are', 'is', 'were', 'be'], answer: 1, explain: 'not only...but also 连接主语时，谓语与靠近的主语 teacher 一致。' },
  { id: 'q-eng-4', subject: 'english', topic: 'english-yuedu', stem: 'This is the book ___ I bought yesterday.', options: ['who', 'what', 'that', 'whose'], answer: 2, explain: '先行词为物，定语从句用 that 或 which 引导。' },
  { id: 'q-eng-5', subject: 'english', topic: 'english-cihui', stem: 'The word "abandon" most probably means ___.', options: ['give up', 'pick up', 'look up', 'set up'], answer: 0, explain: 'abandon 意为“放弃、抛弃”。' },
  // 语文
  { id: 'q-chi-1', subject: 'chinese', topic: 'chinese-gushi', stem: '“先天下之忧而忧，后天下之乐而乐”出自？', options: ['《醉翁亭记》', '《岳阳楼记》', '《出师表》', '《滕王阁序》'], answer: 1, explain: '出自范仲淹《岳阳楼记》。' },
  { id: 'q-chi-2', subject: 'chinese', topic: 'chinese-gushi', stem: '“会当凌绝顶”的下一句是？', options: ['一览众山小', '孤帆远影碧空尽', '唯见长江天际流', '不畏浮云遮望眼'], answer: 0, explain: '杜甫《望岳》：“会当凌绝顶，一览众山小。”' },
  { id: 'q-chi-3', subject: 'chinese', topic: 'chinese-yuyan', stem: '成语“目不暇接”的意思是？', options: ['眼睛看不清', '东西太多来不及看', '注意力不集中', '目光短浅'], answer: 1, explain: '形容东西太多，眼睛看不过来。' },
  { id: 'q-chi-4', subject: 'chinese', topic: 'chinese-changshi', stem: '《红楼梦》的作者是？', options: ['罗贯中', '施耐庵', '曹雪芹', '吴承恩'], answer: 2, explain: '《红楼梦》前八十回作者为曹雪芹。' },
  { id: 'q-chi-5', subject: 'chinese', topic: 'chinese-wenyan', stem: '“予独爱莲之出淤泥而不染”中“之”的用法是？', options: ['代词，它', '助词，取消句子独立性', '动词，到', '助词，的'], answer: 1, explain: '主谓之间用“之”，取消句子独立性。' },
];

const FORMULAS = [
  { id: 'f1', category: '数学', name: '一元二次方程求根', expr: 'x = (-b ± √(b²-4ac)) / 2a', note: '判别式 Δ=b²-4ac' },
  { id: 'f2', category: '数学', name: '等差通项', expr: 'aₙ = a₁ + (n-1)d', note: '前 n 项和 Sn = n(a₁+aₙ)/2' },
  { id: 'f3', category: '数学', name: '等比通项', expr: 'aₙ = a₁·qⁿ⁻¹', note: 'Sn = a₁(1-qⁿ)/(1-q)，q≠1' },
  { id: 'f4', category: '数学', name: '两角和正弦', expr: 'sin(α+β) = sinαcosβ + cosαsinβ', note: '余弦、正切公式成对记忆' },
  { id: 'f5', category: '数学', name: '导数幂函数', expr: '(xⁿ)′ = n·xⁿ⁻¹', note: '(sinx)′=cosx, (eˣ)′=eˣ' },
  { id: 'f6', category: '数学', name: '点到直线距离', expr: 'd = |Ax₀+By₀+C| / √(A²+B²)', note: '直线 Ax+By+C=0' },
  { id: 'f7', category: '数学', name: '圆的方程', expr: '(x-a)² + (y-b)² = r²', note: '圆心 (a,b)，半径 r' },
  { id: 'f8', category: '物理', name: '匀变速速度', expr: 'v = v₀ + at', note: '位移 x = v₀t + ½at²' },
  { id: 'f9', category: '物理', name: '牛顿第二定律', expr: 'F合 = ma', note: '方向与合外力一致' },
  { id: 'f10', category: '物理', name: '动能定理', expr: 'W合 = ½mv² - ½mv₀²', note: '合外力做功等于动能变化' },
  { id: 'f11', category: '物理', name: '动量守恒', expr: 'm₁v₁ + m₂v₂ = m₁v₁′ + m₂v₂′', note: '系统合外力为零时成立' },
  { id: 'f12', category: '物理', name: '万有引力', expr: 'F = G·m₁m₂ / r²', note: 'G = 6.67×10⁻¹¹ N·m²/kg²' },
  { id: 'f13', category: '物理', name: '电场强度', expr: 'E = F/q', note: '匀强电场 E = U/d' },
  { id: 'f14', category: '物理', name: '法拉第电磁感应', expr: 'E = n·ΔΦ/Δt', note: 'n 为线圈匝数' },
  { id: 'f15', category: '物理', name: '欧姆定律', expr: 'I = U/R', note: '闭合电路 I = E/(R+r)' },
  { id: 'f16', category: '化学', name: '物质的量', expr: 'n = m / M = N / Nₐ = V / Vm', note: '标准状况 Vm = 22.4 L/mol' },
  { id: 'f17', category: '化学', name: '物质的量浓度', expr: 'c = n / V', note: 'V 单位为 L' },
  { id: 'f18', category: '化学', name: 'pH 计算', expr: 'pH = -lg[H⁺]', note: '常温下 pOH = 14 - pH' },
  { id: 'f19', category: '生物', name: '光合作用总反应', expr: '6CO₂ + 6H₂O → C₆H₁₂O₆ + 6O₂', note: '条件：光照、叶绿体' },
  { id: 'f20', category: '生物', name: '遗传分离定律', expr: 'Aa × Aa → 3A_ : 1aa', note: '测交比 1:1' },
];

const LIBRARY = [
  {
    id: 'doc-math', title: '高中数学公式速查手册', subject: 'math', vip: false,
    file: 'math-formulas.md', desc: '函数、三角、数列、解析几何、导数五大板块常考公式，考前 10 分钟速览。',
  },
  {
    id: 'doc-english', title: '高考英语高频词汇 300', subject: 'english', vip: true,
    file: 'english-words.md', desc: '按主题分类的高频词与熟词僻义，配例句与搭配。',
  },
  {
    id: 'doc-chinese', title: '文言实词 120 例', subject: 'chinese', vip: false,
    file: 'chinese-wenyan.md', desc: '高考大纲 120 个文言实词，释义 + 课内例句 + 迁移练习。',
  },
  {
    id: 'doc-chemistry', title: '必背化学方程式清单', subject: 'chemistry', vip: false,
    file: 'chemistry-equations.md', desc: '无机 + 有机常考方程式，含条件与现象标注。',
  },
  {
    id: 'doc-biology', title: '生物核心概念手册', subject: 'biology', vip: true,
    file: 'biology-concepts.md', desc: '必修 + 选择性必修核心概念与过程图，适合二轮复习。',
  },
  {
    id: 'doc-essay', title: '作文素材库：人物与金句', subject: 'chinese', vip: true,
    file: 'essay-material.md', desc: '20 位人物素材 + 40 条可用金句，按主题分类。',
  },
];

const docs = {
  'math-formulas.md': `# 高中数学公式速查手册

> 适用：高一 ~ 高三 · 高考一轮 / 二轮复习

## 一、集合与函数

1. 二次方程求根：$x = \\frac{-b \\pm \\sqrt{b^2-4ac}}{2a}$，判别式 $\\Delta = b^2-4ac$。
2. 两角和差：$\\sin(\\alpha\\pm\\beta)=\\sin\\alpha\\cos\\beta\\pm\\cos\\alpha\\sin\\beta$。
3. 二倍角：$\\sin2\\alpha=2\\sin\\alpha\\cos\\alpha$，$\\cos2\\alpha=1-2\\sin^2\\alpha$。
4. 基本不等式：$a+b \\ge 2\\sqrt{ab}$（$a,b>0$），当且仅当 $a=b$ 取等。

## 二、数列

1. 等差：$a_n=a_1+(n-1)d$，$S_n=\\frac{n(a_1+a_n)}{2}$。
2. 等比：$a_n=a_1q^{n-1}$，$S_n=\\frac{a_1(1-q^n)}{1-q}\\ (q\\ne1)$。
3. 裂项：$\\frac{1}{n(n+1)}=\\frac{1}{n}-\\frac{1}{n+1}$。
4. 错位相减：适用于「等差 × 等比」型求和。

## 三、三角函数

1. 正弦定理：$\\frac{a}{\\sin A}=\\frac{b}{\\sin B}=\\frac{c}{\\sin C}=2R$。
2. 余弦定理：$a^2=b^2+c^2-2bc\\cos A$。
3. 辅助角公式：$a\\sin x+b\\cos x=\\sqrt{a^2+b^2}\\sin(x+\\varphi)$。

## 四、解析几何

1. 点线距离：$d=\\frac{|Ax_0+By_0+C|}{\\sqrt{A^2+B^2}}$。
2. 圆：$(x-a)^2+(y-b)^2=r^2$。
3. 椭圆：$\\frac{x^2}{a^2}+\\frac{y^2}{b^2}=1$，$c^2=a^2-b^2$，离心率 $e=\\frac{c}{a}$。
4. 双曲线：$\\frac{x^2}{a^2}-\\frac{y^2}{b^2}=1$，$c^2=a^2+b^2$，渐近线 $y=\\pm\\frac{b}{a}x$。
5. 抛物线：$y^2=2px$，焦点 $(\\frac{p}{2},0)$，准线 $x=-\\frac{p}{2}$。

## 五、导数

1. $(x^n)'=nx^{n-1}$，$(\\sin x)'=\\cos x$，$(\\cos x)'=-\\sin x$。
2. $(e^x)'=e^x$，$(\\ln x)'=\\frac{1}{x}$。
3. 极值判定：导数为 0 且左右变号。
4. 恒成立：转化为最值问题，注意端点与定义域。

## 六、概率统计

1. 条件概率：$P(B|A)=\\frac{P(AB)}{P(A)}$。
2. 二项分布：$E(X)=np$，$D(X)=np(1-p)$。
3. 正态分布：$P(\\mu-\\sigma<X<\\mu+\\sigma)\\approx0.6827$。
`,
  'english-words.md': `# 高考英语高频词汇 300（节选）

> 按主题整理，附搭配与例句。完整版可在资料库下载。

## 一、学习与成长

- **acquire** v. 获得，习得 — acquire knowledge / skills
  - We acquire language through constant exposure.
- **concentrate** v. 集中（注意力） — concentrate on
  - It is hard to concentrate in a noisy room.
- **diligent** adj. 勤奋的 — a diligent student
- **inspire** v. 激励，启发 — inspire sb. to do sth.
- **potential** n. 潜力 / adj. 潜在的 — realize one's potential

## 二、环境与科技

- **sustainable** adj. 可持续的 — sustainable development
- **emission** n. 排放 — carbon emissions
- **innovation** n. 创新 — technological innovation
- **artificial** adj. 人工的 — artificial intelligence
- **efficient** adj. 高效的 — an efficient way to ...

## 三、社会与文化

- **tradition** n. 传统 — cultural tradition
- **diversity** n. 多样性 — cultural diversity
- **volunteer** n. 志愿者 / v. 自愿做
- **responsibility** n. 责任 — take responsibility for
- **cooperation** n. 合作 — in cooperation with

## 四、熟词僻义

- **address** v. 处理；应对 — address the problem
- **book** v. 预订 — book a ticket
- **company** n. 陪伴 — keep sb. company
- **figure** n. 数字；人物 — a key figure
- **last** v. 持续 — The meeting lasted two hours.

## 五、写作可复用句型

1. It is universally acknowledged that ...
2. Only by doing so can we ...
3. What impresses me most is that ...
4. There is no denying that ...
5. Compared with ..., ... has more advantages.
`,
  'chinese-wenyan.md': `# 文言实词 120 例（节选）

> 高考大纲要求掌握的 120 个文言实词，释义 + 例句。

## 一、爱 / 安 / 被 / 倍

- **爱**：①喜爱 ②吝惜。「爱其子，择师而教之」（喜爱）；「不爱珍器重宝肥饶之地」（吝惜）。
- **安**：①安稳 ②哪里 ③使……安定。「安求其能千里也」（怎么）。
- **被**：①覆盖 ②遭受 ③通“披”。“被发行吟泽畔”（披散）。
- **倍**：①加倍 ②通“背”，背叛。「愿伯具言臣之不敢倍德也」。

## 二、本 / 鄙 / 兵 / 病

- **本**：①草木的根 ②本来 ③推究。「臣闻求木之长者，必固其根本」。
- **鄙**：①边邑 ②见识短浅。「先帝不以臣卑鄙」。
- **兵**：①兵器 ②军队 ③战争。「收天下之兵，聚之咸阳」。
- **病**：①疾病 ②困苦 ③责备。「向吾不为斯役，则久已病矣」。

## 三、察 / 朝 / 曾 / 乘

- **察**：①观察 ②考察后推荐。「察邻国之政」。
- **朝**：①早晨 ②朝廷 ③朝见。「朝服衣冠」。
- **曾**：①曾经 ②竟然 ③通“层”。“曾不若孀妻弱子”。
- **乘**：①乘坐 ②趁着 ③四匹马。「因利乘便」。

## 四、翻译三原则

1. **信**：忠实原文，不遗漏、不添加。
2. **达**：符合现代汉语表达习惯。
3. **雅**：语言得体、通顺。

> 答题路径：圈出得分点（实词、虚词、句式）→ 逐词对译 → 调整语序 → 检查通顺。
`,
  'chemistry-equations.md': `# 必背化学方程式清单

## 一、金属及其化合物

1. 钠与水：` + '`2Na + 2H₂O = 2NaOH + H₂↑`' + `
2. 铝与氢氧化钠：` + '`2Al + 2NaOH + 2H₂O = 2NaAlO₂ + 3H₂↑`' + `
3. 铁与氯气：` + '`2Fe + 3Cl₂ =点燃= 2FeCl₃`' + `
4. 氧化铝与盐酸：` + '`Al₂O₃ + 6HCl = 2AlCl₃ + 3H₂O`' + `

## 二、非金属及其化合物

1. 氯气与水：` + '`Cl₂ + H₂O ⇌ HCl + HClO`' + `
2. 二氧化硫与氢氧化钠：` + '`SO₂ + 2NaOH = Na₂SO₃ + H₂O`' + `
3. 浓硫酸与铜：` + '`Cu + 2H₂SO₄(浓) =Δ= CuSO₄ + SO₂↑ + 2H₂O`' + `
4. 氮气与氢气：` + '`N₂ + 3H₂ ⇌ 2NH₃`' + `（高温高压、催化剂）

## 三、反应原理

1. 中和热：` + '`H⁺ + OH⁻ = H₂O`' + `，ΔH = -57.3 kJ/mol
2. 电解水：` + '`2H₂O =通电= 2H₂↑ + O₂↑`' + `
3. 原电池（锌铜稀硫酸）：负极 ` + '`Zn - 2e⁻ = Zn²⁺`' + `，正极 ` + '`2H⁺ + 2e⁻ = H₂↑`' + `

## 四、有机化学

1. 甲烷燃烧：` + '`CH₄ + 2O₂ =点燃= CO₂ + 2H₂O`' + `
2. 乙醇催化氧化：` + '`2CH₃CH₂OH + O₂ =Cu/Δ= 2CH₃CHO + 2H₂O`' + `
3. 乙酸与乙醇酯化：` + '`CH₃COOH + C₂H₅OH ⇌ CH₃COOC₂H₅ + H₂O`' + `

## 五、配平要点

- 先配复杂物质，后用原子守恒收尾；
- 离子方程式检查电荷守恒与原子守恒；
- 注意条件（点燃、高温、催化剂）与气体/沉淀符号。
`,
  'biology-concepts.md': `# 生物核心概念手册（节选）

## 一、细胞的结构与功能

- **细胞膜**：流动镶嵌模型，选择透过性；物质运输方式包括自由扩散、协助扩散、主动运输、胞吞胞吐。
- **线粒体**：有氧呼吸的主要场所，含少量 DNA。
- **叶绿体**：光合作用场所，类囊体薄膜上进行光反应。
- **核糖体**：蛋白质合成场所；内质网与高尔基体负责加工运输。

## 二、细胞代谢

1. 酶：降低活化能，具有高效性、专一性、作用条件温和。
2. ATP：直接能源物质，` + '`ATP ⇌ ADP + Pi + 能量`' + `。
3. 光合作用：光反应产生 ATP 与 NADPH，暗反应固定 CO₂ 合成糖类。
4. 有氧呼吸三阶段：细胞质基质（糖酵解）→ 线粒体基质（三羧酸循环）→ 线粒体内膜（氧化磷酸化）。

## 三、遗传与进化

- 分离定律：等位基因随同源染色体分开而分离。
- 自由组合定律：非同源染色体上的非等位基因自由组合。
- 中心法则：DNA → RNA → 蛋白质。
- 自然选择：种群基因频率定向改变，是进化的实质。

## 四、稳态与调节

- 神经调节：反射弧五部分；兴奋在神经纤维上以电信号传导，在突触处单向传递。
- 体液调节：激素通过血液运输，作用于靶器官、靶细胞。
- 免疫调节：非特异性免疫 + 特异性免疫（体液免疫、细胞免疫）。

## 五、生态系统

- 能量流动：单向流动、逐级递减，传递效率 10%~20%。
- 物质循环：碳循环具有全球性。
- 信息传递：调节种间关系，维持生态系统稳定。
`,
  'essay-material.md': `# 作文素材库：人物与金句

> 按主题分类，可直接用于议论文主体段。

## 一、坚持与突破

- **苏炳添**：32 岁跑出 9 秒 83，用科学训练改写亚洲短跑历史。
- **樊锦诗**：扎根敦煌 50 余年，让千年壁画在数字世界永生。
- 金句：所谓天才，不过是把别人喝咖啡的功夫都用在了工作上。

## 二、创新与探索

- **南仁东**：22 年铸就“中国天眼”，把目光投向宇宙深处。
- **屠呦呦**：翻阅古籍、反复实验，从青蒿中提取出青蒿素。
- 金句：科学的种子，是为了人民的收获而生长的。

## 三、责任与担当

- **张桂梅**：扎根大山，用教育改变上千名女孩的命运。
- **钟南山**：两次逆行，用专业与勇气守护公共健康。
- 金句：无穷的远方，无数的人们，都和我有关。

## 四、文化与传承

- **李子柒**：用镜头把田园中国讲给世界听。
- **故宫文物修复师**：以匠心对话时间，让文物“活”起来。
- 金句：文明的长河从不拒绝涓涓细流。

## 五、素材使用模板

1. **观点句** + 2. **人物事例**（谁 + 做了什么 + 结果）+ 3. **分析句**（为什么值得）+ 4. **回扣论点**。
`,
};

// 写入
const content = {
  site: SITE,
  nav: NAV,
  subjects: subjectOut,
  topics,
  ads: ADS,
  quizzes: QUIZZES,
  formulas: FORMULAS,
  library: LIBRARY.map((d) => ({ ...d, file: `library/${d.file}` })),
};

fs.writeFileSync(path.join(contentDir, 'content.json'), JSON.stringify(content, null, 2), 'utf8');
for (const [name, body] of Object.entries(docs)) {
  fs.writeFileSync(path.join(libDir, name), body, 'utf8');
}
console.log(`content.json: ${topics.length} topics, ${subjectOut.length} subjects, ${QUIZZES.length} quizzes`);
