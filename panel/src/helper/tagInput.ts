// 标签输入的分隔符:填 IP / 网段 / MAC 这类地址时,空白、逗号、分号、顿号都当分隔(对齐上游 TagInput 的地址分隔符)。
export const ADDRESS_SEPARATOR = /[\s,，;；、]+/

// 把一串值按分隔符拆成标签数组(去掉首尾空白和空项);对齐上游 TagInput 导出的拆分函数
export const splitTags = (value: string, separator: RegExp = /[,，、\r\n]+/) =>
  value
    .split(separator)
    .map((s) => s.trim())
    .filter(Boolean)
