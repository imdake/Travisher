import type { Locale } from './match'

type Table = Record<string, string>

const en: Table = {
  '正在查找 ffmpeg': 'Looking for ffmpeg',
  '正在读取 ffmpeg 能力': 'Reading ffmpeg capabilities',
  '还没有可用的 ffprobe': 'ffprobe is not available yet',
  '还没有可用的 ffmpeg': 'ffmpeg is not available yet',
  'ffmpeg 还没准备好': 'ffmpeg is not ready yet',
  '指定的位置没有同时找到 ffmpeg 和 ffprobe': 'ffmpeg and ffprobe were not both found in that location',
  '没有找到 ffmpeg 和 ffprobe': 'ffmpeg and ffprobe were not found',
  '请先添加文件': 'Add files first',
  '请填写预设名称': 'Enter a preset name',
  '还不能保存预设': 'Presets cannot be saved yet',
  '还不能删除预设': 'Presets cannot be deleted yet',
  '还不能保存收藏': 'Favorites cannot be saved yet',
  '还不能清空历史': 'History cannot be cleared yet',
  '队列还没准备好': 'The queue is not ready yet',
  '文件已不存在': 'The file is gone',
  '日志已不存在': 'The log is gone',
  '日志路径无效': 'The log path is invalid',
  '没有日志': 'No log',
  '任务不存在': 'Task not found',
  '任务数据为空': 'Task data is empty',
  '这个任务已经结束': 'This task has already finished',
  '只能暂停正在运行的任务': 'Only a running task can be paused',
  '只能继续已暂停的任务': 'Only a paused task can be resumed',
  '只能重试失败、取消或中断的任务': 'Only failed, canceled, or interrupted tasks can be retried',
  '请先取消任务': 'Cancel the task first',
  '命令是空的': 'The command is empty',
  '没有可执行的命令': 'There is no command to run',
  '没有文件路径': 'No file path',
  '无法读取这个文件': 'Could not read this file',
  '文件里没有可用的音频、视频、图片或字幕': 'The file has no usable audio, video, image, or subtitle',
  '媒体信息解析失败': 'Could not parse media info',
  '无法生成预览': 'Could not create a preview',
  '无法生成预览片段': 'Could not create a preview clip',
  '无法生成波形': 'Could not create a waveform',
  '无法试处理': 'Could not run the trial',
  '请选择要录制的屏幕': 'Choose a screen to record',
  '请选择文件并填写推流地址': 'Choose a file and enter a stream URL',
  '已经在录制或推流': 'Already recording or streaming',
  '当前没有正在进行的录制或推流': 'Nothing is recording or streaming',
  '没有生成录制文件': 'No recording file was created',
  '无法保存录制文件': 'Could not save the recording',
  'WebM 不能使用 AAC，请改用 Opus': 'WebM cannot use AAC. Switch to Opus.',
  'WebM 不能使用 H.264 或 H.265，请改用 AV1，或换成 MP4': 'WebM cannot use H.264 or H.265. Switch to AV1, or use MP4.',
  '不重新编码时不能改变分辨率': 'Resolution cannot change when not re-encoding',
  '压缩需要视频流': 'Compression needs a video stream',
  '合并至少需要两个视频': 'Merge needs at least two videos',
  '字幕任务需要视频': 'Subtitle tasks need a video',
  '请同时加入字幕文件，或选择带字幕的视频': 'Add a subtitle file, or choose a video that already has subtitles',
  '画面任务需要视频': 'Picture tasks need a video',
  '这个任务需要图片或视频画面': 'This task needs an image or video picture',
  '这个文件没有音轨': 'This file has no audio track',
  '导出 GIF 需要视频': 'GIF export needs a video',
  '图片转视频需要单张图片': 'Image-to-video needs a single image',
  '请填写目标大小': 'Enter a target size',
  '无法得知时长，不能按目标大小压缩': 'Duration is unknown, so target-size compression cannot run',
  '结束时间必须晚于开始时间': 'End time must be after start time',
  '开始时间超出了文件时长': 'Start time is past the file duration',
  '这些文件的编码或画面尺寸不同，不能直接拼接': 'These files have different codecs or sizes and cannot be joined directly',
  '文件损坏或不完整。建议先用播放器确认能否打开，或换一个源文件。': 'The file is damaged or incomplete. Try opening it in a player, or use another source.',
  '当前 ffmpeg 没有这个编码器。建议改用软件编码，或重新扫描能力。': 'This ffmpeg build does not have that encoder. Use software encoding, or scan again.',
  '目标格式不支持当前编码。建议改用重新编码，或换成 MKV。': 'The target format does not support the current codec. Re-encode, or switch to MKV.',
  '没有写入权限。建议换一个输出目录，或检查文件夹权限。': 'No write permission. Choose another output folder, or check folder permissions.',
  '磁盘已满。建议清理空间后再试。': 'The disk is full. Free some space and try again.',
  '分辨率不是偶数。建议在画面任务里缩放，或让软件自动调整。': 'The resolution is not even. Scale it in Picture, or let the app adjust it.',
  '缺少字幕字体。建议安装中文字体后再烧录。': 'A subtitle font is missing. Install a font and burn in again.',
  '网络中断。建议检查推流地址和网络后再试。': 'The network dropped. Check the stream URL and connection, then try again.',
  '没有录屏或麦克风权限。建议在系统设置里允许后再录。': 'Screen or microphone permission is missing. Allow it in system settings and record again.',
  '处理失败。可以打开日志查看原始输出。': 'Processing failed. Open the log to see the original output.',
  '转成 MP4': 'Convert to MP4',
  '压缩到较小体积': 'Compress to a smaller size',
  '提取 AAC 音频': 'Extract AAC audio',
  '转码': 'Convert', '压缩': 'Compress', '剪切': 'Trim', '图像': 'Image', '合并': 'Merge', '音频': 'Audio', '字幕': 'Subtitles', '画面': 'Picture', '全部参数': 'All parameters', '导入命令': 'Import command',
}

const tables: Record<Locale, Table> = {
  'zh-CN': {},
  en,
  'zh-TW': {
    ...en,
    '正在查找 ffmpeg': '正在尋找 ffmpeg',
    '正在读取 ffmpeg 能力': '正在讀取 ffmpeg 能力',
    '还没有可用的 ffprobe': '還沒有可用的 ffprobe',
    '还没有可用的 ffmpeg': '還沒有可用的 ffmpeg',
    'ffmpeg 还没准备好': 'ffmpeg 還沒準備好',
    '请先添加文件': '請先加入檔案',
    '文件已不存在': '檔案已不存在',
    '转码': '轉碼', '压缩': '壓縮', '剪切': '剪輯', '图像': '影像', '合并': '合併', '音频': '音訊', '画面': '畫面', '全部参数': '全部參數', '导入命令': '匯入命令',
    '转成 MP4': '轉成 MP4', '压缩到较小体积': '壓縮到較小體積', '提取 AAC 音频': '擷取 AAC 音訊',
  },
  ja: en,
  ko: en,
  es: en,
  fr: en,
  de: en,
}

const prefixes: { zh: string, en: string }[] = [
  { zh: '当前 ffmpeg 没有编码器 ', en: 'This ffmpeg build has no encoder ' },
  { zh: '当前 ffmpeg 没有 ', en: 'This ffmpeg build does not have ' },
  { zh: '当前 ffmpeg 不能写出 ', en: 'This ffmpeg build cannot write ' },
  { zh: '导入命令 · ', en: 'Import command · ' },
  { zh: '无法运行 ffmpeg：', en: 'Could not run ffmpeg: ' },
  { zh: '读取 ', en: 'Could not read ' },
]

// 把后端返回的中文提示翻成当前界面语言。对不上时保留原文。
export function translateBackend(locale: Locale, text: string) {
  if (!text || locale === 'zh-CN') return text
  const table = tables[locale] || en
  if (table[text]) return table[text]
  if (en[text] && locale !== 'en') return en[text]
  for (const item of prefixes) {
    if (text.startsWith(item.zh)) {
      const rest = text.slice(item.zh.length)
      if (locale === 'zh-TW') return text
      return item.en + rest
    }
  }
  if (text.includes(' · ')) {
    const [head, ...tail] = text.split(' · ')
    const mapped = table[head] || (locale === 'en' ? en[head] : en[head])
    if (mapped) return [mapped, ...tail].join(' · ')
  }
  return text
}
