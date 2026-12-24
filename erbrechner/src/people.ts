/* Texte für Familienbaum, Personenfenster und Erbfluss. sex: [weiblich, männlich]. */
import type { Lang } from './i18n';
type Key = 'title' | 'tap' | 'tapResult' | 'addChild' | 'addSib' | 'addPartner' | 'addGrandchild' | 'addNephew' | 'name' | 'nameHint' | 'who' | 'done' | 'close' | 'del' | 'undo' | 'removed' | 'died' | 'status' | 'alive' | 'dead' | 'edit' | 'river' | 'estate' | 'all' | 'moved';
export interface PeopleText extends Record<Key, string> { sex: Record<'child' | 'grandchild' | 'sibling' | 'nephew' | 'partner' | 'cohabit' | 'me', [string, string]>; grand: [string, string] }
export const people: Record<Lang, PeopleText> = {
  de: {
    title: 'Der Familienbaum', tap: 'Hier können Sie Personen hinzufügen. Tippen Sie auf eine Person, um den Namen einzutragen.', tapResult: 'Farbig ist, wer erbt. Tippen Sie auf eine Person, um sie zu ändern.',
    addChild: 'Kind', addSib: 'Geschwister', addPartner: 'Partner/in', addGrandchild: 'Enkelkind hinzufügen', addNephew: 'Nichte oder Neffe hinzufügen',
    name: 'Name (freiwillig)', nameHint: 'Der Name wird nicht gespeichert.', who: 'Wer ist das?', done: 'Fertig', close: 'Schließen', del: 'Aus dem Baum löschen', undo: 'Rückgängig', removed: '{who} gelöscht.',
    died: 'Diese Person ist gestorben und hatte selbst Kinder', status: 'Lebt diese Person?', alive: 'Ja, lebt', dead: 'Nein, verstorben', edit: 'ändern',
    river: 'Wer bekommt wie viel?', estate: 'Erbe', all: 'zusammen', moved: 'Bekommt eine Person mehr, bekommen die anderen automatisch weniger.',
    sex: { child: ['Tochter', 'Sohn'], grandchild: ['Enkelin', 'Enkel'], sibling: ['Schwester', 'Bruder'], nephew: ['Nichte', 'Neffe'], partner: ['Ehefrau', 'Ehemann'], cohabit: ['Lebensgefährtin', 'Lebensgefährte'], me: ['Frau', 'Mann'] }, grand: ['Oma', 'Opa'],
  },
  en: {
    title: 'The family tree', tap: 'You can add people here. Tap a person to enter their name.', tapResult: 'People in colour inherit. Tap a person to change something.',
    addChild: 'Child', addSib: 'Sibling', addPartner: 'Partner', addGrandchild: 'Add a grandchild', addNephew: 'Add a niece or nephew',
    name: 'Name (optional)', nameHint: 'The name is not saved.', who: 'Who is this?', done: 'Done', close: 'Close', del: 'Remove from the tree', undo: 'Undo', removed: '{who} removed.',
    died: 'This person has died and had children', status: 'Is this person alive?', alive: 'Yes, alive', dead: 'No, deceased', edit: 'change',
    river: 'Who gets how much?', estate: 'Estate', all: 'together', moved: 'If one person gets more, the others automatically get less.',
    sex: { child: ['Daughter', 'Son'], grandchild: ['Granddaughter', 'Grandson'], sibling: ['Sister', 'Brother'], nephew: ['Niece', 'Nephew'], partner: ['Wife', 'Husband'], cohabit: ['Partner (f)', 'Partner (m)'], me: ['Woman', 'Man'] }, grand: ['Grandma', 'Grandpa'],
  },
  fa: {
    title: 'شجره‌نامهٔ خانواده', tap: 'اینجا می‌توانید افراد خانواده را اضافه کنید. روی هر شخص بزنید تا اسمش را بنویسید.', tapResult: 'هر کس رنگی است ارث می‌برد. برای تغییر، روی شخص بزنید.',
    addChild: 'فرزند', addSib: 'خواهر یا برادر', addPartner: 'همسر', addGrandchild: 'اضافه کردن نوه', addNephew: 'اضافه کردن بچهٔ خواهر یا برادر',
    name: 'اسم (اختیاری)', nameHint: 'اسم ذخیره نمی‌شود.', who: 'این شخص کیست؟', done: 'تمام', close: 'بستن', del: 'حذف از شجره‌نامه', undo: 'برگرداندن', removed: '{who} حذف شد.',
    died: 'این شخص فوت کرده و خودش بچه داشت', status: 'این شخص زنده است؟', alive: 'بله، زنده است', dead: 'نه، فوت کرده', edit: 'تغییر',
    river: 'به چه کسی چقدر می‌رسد؟', estate: 'ارث', all: 'با هم', moved: 'اگر سهم کسی بیشتر شود، سهم بقیه خودبه‌خود کمتر می‌شود.',
    sex: { child: ['دختر', 'پسر'], grandchild: ['نوهٔ دختر', 'نوهٔ پسر'], sibling: ['خواهر', 'برادر'], nephew: ['دخترِ خواهر/برادر', 'پسرِ خواهر/برادر'], partner: ['همسر (زن)', 'همسر (مرد)'], cohabit: ['شریک زندگی (زن)', 'شریک زندگی (مرد)'], me: ['زن', 'مرد'] }, grand: ['مادربزرگ', 'پدربزرگ'],
  },
};
