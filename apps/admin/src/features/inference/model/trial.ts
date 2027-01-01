/** Count Unicode code points, as the server does. A supplementary character
 * occupies two textarea code units but only one place in the trial budget. */
export function checkTrial(value: string) {
  const count = Array.from(value).length;
  let warning = "";
  if (/cos[da]1_/i.test(value)) {
    warning = "发现论坛设备密钥或令牌标记。请清除凭据，切勿发送给模型。";
  } else if (/[\u0000-\u0008\u000b\u000c\u000e-\u001f\u007f-\u009f\u061c\u200e\u200f\u202a-\u202e\u2066-\u2069\ud800-\udfff]/u.test(value)) {
    warning = "输入中含有控制字符或异常文字方向标记，请检查原文。";
  } else if (count > 2000) {
    warning = "单次最多输入 2000 个字符，请缩短文字。";
  }
  return { count, warning, ready: !warning && value.trim().length > 0 };
}
