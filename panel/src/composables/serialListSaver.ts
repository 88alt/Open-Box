import type { Ref } from 'vue'

// 列表型档案(终端分流)的保存(上游 serialListSaver 的同款):
// 拖拽排序、开关会连着触发,直接 fire-and-forget 会并发写——后发出去的请求带着旧快照,
// 回来时把前一次的改动盖回去。这里的做法是:立刻更新本地列表让界面跟手,保存排成一条链,
// 只让最新那一次真的落盘;成功就把服务端返回的整份档案 apply 回来,失败先 onError 再 reload 回填。
export const useSerialListSaver = <Item, Saved>(opts: {
  list: Ref<Item[]>
  save: (next: Item[]) => Promise<Saved>
  reload: () => Promise<Saved>
  apply: (value: Saved) => void
  onSaved?: () => void
  onError?: (error: unknown) => void
}) => {
  let chain: Promise<void> = Promise.resolve()
  let seq = 0

  const persist = (next: Item[]) => {
    opts.list.value = next
    const mine = ++seq
    chain = chain.then(async () => {
      // 排队期间又来了新的改动,这次已经过时了,连请求都不用发
      if (mine !== seq) return
      try {
        const saved = await opts.save(opts.list.value)
        if (mine !== seq) return
        opts.apply(saved)
        opts.onSaved?.()
      } catch (error) {
        if (mine !== seq) return
        opts.onError?.(error)
        // 落盘失败:本地列表可能和服务端不一致了,拉一份回来盖掉
        try {
          const fresh = await opts.reload()
          if (mine === seq) opts.apply(fresh)
        } catch {
          // 连读取都失败就保持现状,错误已经提示过了
        }
      }
    })
    return chain
  }

  return { persist }
}
