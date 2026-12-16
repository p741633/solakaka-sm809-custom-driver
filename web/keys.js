'use strict';
// Language helper and static tables shared by the UI.

let LANG = 'en';
const L = (ru, en) => (LANG === 'ru' ? ru : en);

// Language-neutral key cap names; the rest is translated in keyName().
const HID_CAP = (() => {
  const n = {};
  for (let i = 0; i < 26; i++) n[4 + i] = String.fromCharCode(65 + i);
  for (let i = 1; i <= 9; i++) n[29 + i] = String(i);
  n[39] = '0';
  Object.assign(n, {
    40: 'Enter', 41: 'Esc', 42: 'Backspace', 43: 'Tab', 45: '-', 46: '=', 47: '[', 48: ']',
    49: '\\', 51: ';', 52: "'", 53: '`', 54: ',', 55: '.', 56: '/', 57: 'Caps Lock',
    70: 'Print Screen', 71: 'Scroll Lock', 72: 'Pause', 73: 'Insert', 74: 'Home', 75: 'Page Up',
    76: 'Delete', 77: 'End', 78: 'Page Down', 79: '→', 80: '←', 81: '↓', 82: '↑',
    83: 'Num Lock', 84: 'Num /', 85: 'Num *', 86: 'Num -', 87: 'Num +', 88: 'Num Enter',
    98: 'Num 0', 99: 'Num .', 100: '\\ (ISO)',
  });
  for (let i = 1; i <= 9; i++) n[88 + i] = 'Num ' + i;
  for (let i = 1; i <= 12; i++) n[57 + i] = 'F' + i;
  for (let i = 13; i <= 24; i++) n[91 + i] = 'F' + i;
  return n;
})();

function keyName(c) {
  if (HID_CAP[c]) return HID_CAP[c];
  const mod = ['Ctrl', 'Shift', 'Alt', 'Win'];
  if (c >= 224 && c <= 227) return mod[c - 224] + L(' (лев.)', ' (left)');
  if (c >= 228 && c <= 231) return mod[c - 228] + L(' (прав.)', ' (right)');
  const t = {
    44: ['Пробел', 'Space'], 101: ['Меню', 'Menu'],
    127: ['Без звука (клав.)', 'Mute (keyboard)'], 128: ['Громкость + (клав.)', 'Volume + (keyboard)'], 129: ['Громкость − (клав.)', 'Volume − (keyboard)'],
    240: ['ЛКМ', 'Left click'], 241: ['ПКМ', 'Right click'], 242: ['Колесо (СКМ)', 'Middle click'],
    243: ['Кнопка 4 (назад)', 'Button 4 (back)'], 244: ['Кнопка 5 (вперёд)', 'Button 5 (forward)'],
  }[c];
  return t ? L(t[0], t[1]) : L('код ', 'code ') + c;
}

// Groups for the key combo picker.
const KEY_GROUPS = () => [
  [L('Буквы', 'Letters'), Array.from({ length: 26 }, (_, i) => 4 + i)],
  [L('Цифры', 'Digits'), [30, 31, 32, 33, 34, 35, 36, 37, 38, 39]],
  [L('Модификаторы', 'Modifiers'), [224, 225, 226, 227, 228, 229, 230, 231]],
  [L('Управление', 'Navigation & editing'), [40, 41, 42, 43, 44, 57, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 70, 71, 72, 101]],
  [L('Символы', 'Symbols'), [45, 46, 47, 48, 49, 51, 52, 53, 54, 55, 56, 100]],
  [L('F-клавиши', 'Function keys'), [58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115]],
  [L('Цифровой блок', 'Numpad'), [83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99]],
];
// Physical SM809 mouse photograph embedded with the UI. Keep this local asset
// instead of loading the product image from the network at runtime. The light
// theme uses the white-background photograph and the dark theme uses the
// matching black-background variant; both files have the same 1600×1600
// framing, so the button marker coordinates apply to either one.
const SM809_MOUSE_PHOTO = 'assets/sm809-mouse.jpg';
const SM809_MOUSE_PHOTO_DARK = 'assets/sm809-mouse-dark.jpg';

// Physical button number -> marker position in percent of the original
// 1600x1600 photograph (x across, y down). Buttons 1-9 are the thumb-panel
// buttons, 10-11 are the two buttons above that panel, 12 is Left Click,
// 13 is Right Click, 14 is the scroll wheel/middle button, and 15/16 are
// DPI+ / DPI-.
//
// The positions were transcribed from the official SM809 web driver's
// numbered mouse diagram (images/V1000_SM809/mouse_nr.png), then registered
// onto this photograph so the markers sit on the actual button surfaces.
// This table contains physical positions only: the physical-button number ->
// protocol-slot mapping comes from the server's capture-derived
// physicalButtons list and is never inferred from list order.
const SM809_MOUSE_BUTTONS = {
  1: { x: 34.59, y: 45.52 },
  2: { x: 34.25, y: 56.05 },
  3: { x: 38.40, y: 52.52 },
  4: { x: 42.36, y: 49.66 },
  5: { x: 36.55, y: 65.55 },
  6: { x: 40.46, y: 61.62 },
  7: { x: 39.77, y: 75.79 },
  8: { x: 43.48, y: 70.71 },
  9: { x: 44.99, y: 62.98 },
  10: { x: 44.49, y: 24.54 },
  11: { x: 46.60, y: 32.78 },
  12: { x: 51.43, y: 21.30 },
  13: { x: 64.80, y: 19.59 },
  14: { x: 62.53, y: 29.18 },
  15: { x: 65.76, y: 48.13 },
  16: { x: 66.66, y: 56.25 },
};

const LIGHT_MODES = [
  ['Выключено', 'Off'], ['Мерцание звёзд', 'Twinkling stars'], ['Цветной поток', 'Colorful streaming'],
  ['Семицветное растяжение', 'Seven-color stretch'], ['Семицветное мигание', 'Seven-color flashing'],
  ['Цветное дыхание', 'Colorful breathing'], ['Семицветные вспышки', 'Explosion flash'], ['Цветная заливка', 'Colorful coverage'],
  ['Красный', 'Red'], ['Зелёный', 'Green'], ['Синий', 'Blue'],
];
const LIGHT_SWATCH = [
  '#333', 'radial-gradient(circle,#fff 0 2px,#223 3px) 0 0/12px 10px', 'linear-gradient(90deg,#f00,#ff0,#0f0,#0ff,#00f,#f0f)',
  'linear-gradient(90deg,#f00,#f80,#ff0,#0f0,#0ff,#00f,#90f)', 'repeating-linear-gradient(90deg,#f00 0 14px,#0f0 14px 28px,#00f 28px 42px)',
  'linear-gradient(90deg,#300,#f0f,#003)', 'radial-gradient(circle,#fff,#f80,#f00)', 'linear-gradient(90deg,#0ff,#f0f,#ff0)',
  '#e53935', '#43a047', '#1e88e5',
];

// Standard palette of the MFC colour button used by the vendor Windows app (8×5).
const PALETTE = [
  ['#000000', 'Чёрный', 'Black'], ['#993300', 'Коричневый', 'Brown'], ['#333300', 'Оливково-зелёный', 'Olive green'], ['#003300', 'Тёмно-зелёный', 'Dark green'],
  ['#003366', 'Тёмно-бирюзовый', 'Dark teal'], ['#000080', 'Тёмно-синий', 'Dark blue'], ['#333399', 'Индиго', 'Indigo'], ['#333333', 'Серый 80%', 'Gray 80%'],
  ['#800000', 'Тёмно-красный', 'Dark red'], ['#ff6600', 'Оранжевый', 'Orange'], ['#808000', 'Тёмно-жёлтый', 'Dark yellow'], ['#008000', 'Зелёный', 'Green'],
  ['#008080', 'Сине-зелёный', 'Teal'], ['#0000ff', 'Синий', 'Blue'], ['#666699', 'Сине-серый', 'Blue gray'], ['#808080', 'Серый 50%', 'Gray 50%'],
  ['#ff0000', 'Красный', 'Red'], ['#ff9900', 'Светло-оранжевый', 'Light orange'], ['#99cc00', 'Лайм', 'Lime'], ['#339966', 'Цвет морской волны', 'Sea green'],
  ['#33cccc', 'Аква', 'Aqua'], ['#3366ff', 'Светло-синий', 'Light blue'], ['#800080', 'Фиолетовый', 'Violet'], ['#999999', 'Серый 40%', 'Gray 40%'],
  ['#ff00ff', 'Розовый', 'Pink'], ['#ffcc00', 'Золотой', 'Gold'], ['#ffff00', 'Жёлтый', 'Yellow'], ['#00ff00', 'Ярко-зелёный', 'Bright green'],
  ['#00ffff', 'Бирюзовый', 'Turquoise'], ['#00ccff', 'Голубой', 'Sky blue'], ['#993366', 'Сливовый', 'Plum'], ['#c0c0c0', 'Серый 25%', 'Gray 25%'],
  ['#ff99cc', 'Светло-розовый', 'Rose'], ['#ffcc99', 'Бежевый', 'Tan'], ['#ffff99', 'Светло-жёлтый', 'Light yellow'], ['#ccffcc', 'Бледно-зелёный', 'Light green'],
  ['#ccffff', 'Светло-бирюзовый', 'Light turquoise'], ['#99ccff', 'Бледно-голубой', 'Pale blue'], ['#cc99ff', 'Сиреневый', 'Lavender'], ['#ffffff', 'Белый', 'White'],
];
