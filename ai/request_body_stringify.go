// 中文导读：请求体的 JSON.stringify 语义编码。
//
// 按 JS JSON.stringify 语义编码请求体（键序、undefined 省略、
// 数字边界），是 marshalRequestBody 的实现路径。
package ai

// replacementCharacter is U+FFFD as encoding/json writes it for an ill-formed byte. A request body that holds it is encoded again by the
// JSON.stringify encoder, which writes a lone UTF-16 surrogate as its escape (jsstring.MarshalKeepingSurrogates states the rule).
var replacementCharacter = []byte("\uFFFD")
