"use strict";
// Every word of the page, in English and in Vietnamese. {0} and {1} are filled in.
const TEXTS = {
  en: {
    navHome: "What can I do?", navToday: "Today", navNotes: "Notes", navMap: "Map", navFacts: "Facts",
    askTitle: "What do you want to do?", askHint: "Say it in your own words, English or Vietnamese",
    tryThese: "For example:", tries: ["what is due this week", "do I have a 10k resistor", "should I take this internship", "I got paid for a lesson"],
    away: "You were last here {0} days ago. You don't have to remember any tool: type what you want, or pick from the list.",
    allTitle: "Everything you can do here", mineGroup: "Added by you",
    toolsFound: "This fits", mayFit: "This may fit", notesFound: "In your notes", maybe: "Closest tools", nothing: "No tool here does that, as far as I can tell.",
    nothingNotes: "No tool here does that, but your notes say something about it.",
    askClaude: "Copy this question for Claude", askedClaude: "Copied. Open a new Claude chat and paste. It holds your words and the list of your tools.",
    moreNotes: "Search all notes for these words",
    missing: "Not on this laptop yet.", missingHow: "Add it", missingNo: "The Second Brain installer adds it. Start that program and tick this tool.",
    python: "Needs Thonny, which was not found on this laptop.",
    opening: "Opening in its own window.", copied: "Copied. Paste it into a new Claude chat.", copyOther: "Copy the other words",
    copyFailed: "Copying did not work. Mark the words and press Ctrl+C.",
    hintPlan: "Claude's plan “{0}” is in Downloads, with changes for {1}.", hintExport: "{0} in Downloads looks like an export of your chats.",
    hintMoney: "Your last money summary is {0} days old.", hintFacts: "You last looked for old facts {0} days ago.", hintFactsNever: "Your notes were not checked for old facts from here yet.",
    hide: "Hide", notes1: "1 note", notesN: "{0} notes",
    dayTitle: "First today", dayOpen: "Show my day", dayLessons: "Lessons today", dayWorking: "Reading your notes…",
    noFolder: "No folder with notes is open. You can still open every tool below.", chooseFolder: "Choose the folder",
    ownTitle: "Add something of your own", ownAbout: "Anything else you built or use often: a program, a folder, a web page, or words that you say to Claude. It is then found like the others.",
    ownName: "Name", ownDoes: "What it does, in one line", ownWords: "Words you might type for it, with commas between", ownOpen: "What to open: the path of a file or folder, or an address", ownSay: "Or words to copy for Claude", ownAdd: "Add it", ownRemove: "Remove", ownOpenButton: "Open",
    foot: "Notes: {0}. This app reads them and never changes them. ", footChange: "Choose another folder", footData: "Its own files are in {0}. Version {1}.",
    startTitle: "Where are your notes?", startAbout: "Choose the folder of your second brain. The app only reads it, and nothing leaves this computer.", sample: "Made-up sample notes",
    startOther: "Another folder", startOpen: "Open", startHow: "In File Explorer, right-click the folder, choose “Copy as path”, then paste it here.",
    search: "Search all notes", found: "{0} found", foundMost: "{0} found, the best {1} are shown", foundNone: "No note has all of these words.",
    unread: "{0} could not be read fully: {1}", files1: "1 file", filesN: "{0} files",
    pick: "Pick a note on the left, or search.", empty: "This folder has no markdown notes (.md files).", noNote: "There is no note with this name",
    changed: "{0}, file last changed {1}. ", onMap: "Show on map", inObsidian: "Open in Obsidian", noLinks: "No other note links here.", linkedFrom: "Linked from {0}",
    mapTitle: "Link map", mapAround: "Around “{0}”", mapOne: "Notes one link away. ", mapAll: "Show every note", mapMost: "The {0} most linked of ", lines1: "1 connection", linesN: "{0} connections",
    mapHow: ". Click a dot to open the note. Scroll to zoom, drag to move.",
    topFolder: "Top folder", otherFolders: "Other folders", zoomIn: "Zoom in", zoomOut: "Zoom out", fit: "Fit", fitHow: "Show the whole map",
    pageToday: "Your day", pageFacts: "Old and contradicting facts", pageMade: "Made {0} by {1}. Click a name to read the note here.", pageNew: "Make it new", pageCheck: "Old notes and broken links",
    pageWorking: "Reading your notes…", pageMissing: "{0} makes this page, and it is not on this laptop yet.", pageTrouble: "{0} could not make a new page. It said:",
    checkTitle: "Notes to check", oldTitle: "Outdated notes", oldThan: "Nothing newer than ", d30: "30 days", d90: "90 days", d180: "180 days", d365: "1 year",
    oldAbout: "{0}, oldest first. The date is the latest one the note gives for itself, or else the day its file last changed.", oldNone: "Every note has a newer date.",
    oldNote: "Note", oldDate: "Latest date", oldDays: "Days ago", inNote: "in the note", fileChanged: "file changed", status: ", status: {0}",
    brokenTitle: "Broken links", brokenAbout: "{0} in {1} lead to a note that is not in this folder.", brokenNone: "Every link between notes leads somewhere.", links1: "1 link", linksN: "{0} links",
    stopped: "The app has stopped. Start it again and use the new window.",
    forClaude: "I want to: {0}\n\nI have these tools on my laptop. Tell me which one fits and how I begin, in two or three lines. If none fits, say so and suggest the simplest way.\n\n{1}",
  },
  vi: {
    navHome: "Tôi làm được gì?", navToday: "Hôm nay", navNotes: "Ghi chú", navMap: "Sơ đồ", navFacts: "Thông tin cũ",
    askTitle: "Bạn muốn làm gì?", askHint: "Cứ nói theo cách của bạn, tiếng Việt hay tiếng Anh đều được",
    tryThese: "Ví dụ:", tries: ["tuần này có gì", "có điện trở 10k không", "có nên nhận chỗ thực tập này không", "vừa nhận tiền dạy thêm"],
    away: "Lần trước bạn mở là {0} ngày trước. Không cần nhớ tên công cụ nào: gõ điều bạn muốn, hoặc chọn trong danh sách.",
    allTitle: "Tất cả những gì làm được ở đây", mineGroup: "Bạn tự thêm",
    toolsFound: "Công cụ phù hợp", mayFit: "Có thể là cái này", notesFound: "Trong ghi chú của bạn", maybe: "Công cụ gần nhất", nothing: "Theo tôi thấy thì chưa có công cụ nào làm việc đó.",
    nothingNotes: "Chưa có công cụ nào làm việc đó, nhưng ghi chú của bạn có nhắc đến.",
    askClaude: "Chép câu hỏi này để hỏi Claude", askedClaude: "Đã chép. Mở một chat Claude mới rồi dán vào. Trong đó có câu của bạn và danh sách công cụ.",
    moreNotes: "Tìm các từ này trong mọi ghi chú",
    missing: "Chưa có trên máy này.", missingHow: "Thêm vào", missingNo: "Trình cài đặt Second Brain sẽ thêm công cụ này. Mở chương trình đó và đánh dấu công cụ này.",
    python: "Cần Thonny, nhưng không tìm thấy trên máy này.",
    opening: "Đang mở trong cửa sổ riêng.", copied: "Đã chép. Dán vào một chat Claude mới.", copyOther: "Chép câu kia",
    copyFailed: "Chưa chép được. Hãy bôi đen câu đó rồi nhấn Ctrl+C.",
    hintPlan: "Kế hoạch “{0}” của Claude đang nằm trong Downloads, có thay đổi cho {1}.", hintExport: "{0} trong Downloads có vẻ là tệp xuất các đoạn chat của bạn.",
    hintMoney: "Bản tóm tắt tiền gần nhất đã {0} ngày.", hintFacts: "Lần trước bạn kiểm tra thông tin cũ là {0} ngày trước.", hintFactsNever: "Ghi chú chưa được kiểm tra thông tin cũ từ đây lần nào.",
    hide: "Ẩn", notes1: "1 ghi chú", notesN: "{0} ghi chú",
    dayTitle: "Việc đầu tiên hôm nay", dayOpen: "Xem cả ngày", dayLessons: "Buổi dạy hôm nay", dayWorking: "Đang đọc ghi chú…",
    noFolder: "Chưa mở thư mục ghi chú nào. Bạn vẫn mở được mọi công cụ bên dưới.", chooseFolder: "Chọn thư mục",
    ownTitle: "Thêm một thứ của riêng bạn", ownAbout: "Bất cứ thứ gì bạn đã làm hoặc hay dùng: một chương trình, một thư mục, một trang web, hoặc câu bạn hay nói với Claude. Sau đó có thể tìm nó như các công cụ khác.",
    ownName: "Tên", ownDoes: "Nó làm gì, trong một dòng", ownWords: "Những từ bạn có thể gõ để tìm nó, cách nhau bằng dấu phẩy", ownOpen: "Mở cái gì: đường dẫn tệp, thư mục hoặc một địa chỉ", ownSay: "Hoặc câu để chép cho Claude", ownAdd: "Thêm", ownRemove: "Gỡ", ownOpenButton: "Mở",
    foot: "Ghi chú: {0}. Ứng dụng chỉ đọc, không bao giờ sửa. ", footChange: "Chọn thư mục khác", footData: "Tệp riêng của ứng dụng nằm ở {0}. Phiên bản {1}.",
    startTitle: "Ghi chú của bạn ở đâu?", startAbout: "Chọn thư mục second brain của bạn. Ứng dụng chỉ đọc, và không có gì rời khỏi máy này.", sample: "Ghi chú mẫu, không có thật",
    startOther: "Thư mục khác", startOpen: "Mở", startHow: "Trong File Explorer, nhấn chuột phải vào thư mục, chọn “Copy as path”, rồi dán vào đây.",
    search: "Tìm trong mọi ghi chú", found: "Tìm thấy {0}", foundMost: "Tìm thấy {0}, hiện {1} kết quả tốt nhất", foundNone: "Không có ghi chú nào chứa đủ các từ này.",
    unread: "{0} không đọc được hết: {1}", files1: "1 tệp", filesN: "{0} tệp",
    pick: "Chọn một ghi chú bên trái, hoặc tìm.", empty: "Thư mục này không có ghi chú markdown (tệp .md).", noNote: "Không có ghi chú nào tên này",
    changed: "{0}, tệp đổi lần cuối {1}. ", onMap: "Xem trên sơ đồ", inObsidian: "Mở trong Obsidian", noLinks: "Không có ghi chú nào liên kết tới đây.", linkedFrom: "Được liên kết từ {0}",
    mapTitle: "Sơ đồ liên kết", mapAround: "Quanh “{0}”", mapOne: "Các ghi chú cách một liên kết. ", mapAll: "Xem mọi ghi chú", mapMost: "{0} ghi chú nhiều liên kết nhất trong ", lines1: "1 liên kết", linesN: "{0} liên kết",
    mapHow: ". Nhấn vào chấm để mở ghi chú. Cuộn để phóng to, kéo để di chuyển.",
    topFolder: "Thư mục gốc", otherFolders: "Thư mục khác", zoomIn: "Phóng to", zoomOut: "Thu nhỏ", fit: "Vừa khung", fitHow: "Xem toàn bộ sơ đồ",
    pageToday: "Hôm nay của bạn", pageFacts: "Thông tin cũ và mâu thuẫn", pageMade: "Tạo lúc {0} bởi {1}. Nhấn vào một tên để đọc ghi chú ngay tại đây.", pageNew: "Tạo lại", pageCheck: "Ghi chú cũ và liên kết hỏng",
    pageWorking: "Đang đọc ghi chú…", pageMissing: "{0} tạo ra trang này, và nó chưa có trên máy.", pageTrouble: "{0} chưa tạo được trang mới. Nó báo:",
    checkTitle: "Ghi chú cần xem lại", oldTitle: "Ghi chú đã cũ", oldThan: "Không có gì mới hơn ", d30: "30 ngày", d90: "90 ngày", d180: "180 ngày", d365: "1 năm",
    oldAbout: "{0}, cũ nhất trước. Ngày là ngày gần nhất ghi trong ghi chú, nếu không có thì là ngày tệp đổi lần cuối.", oldNone: "Mọi ghi chú đều có ngày mới hơn.",
    oldNote: "Ghi chú", oldDate: "Ngày gần nhất", oldDays: "Số ngày trước", inNote: "trong ghi chú", fileChanged: "ngày của tệp", status: ", trạng thái: {0}",
    brokenTitle: "Liên kết hỏng", brokenAbout: "{0} trong {1} dẫn tới ghi chú không có trong thư mục này.", brokenNone: "Mọi liên kết giữa các ghi chú đều đúng.", links1: "1 liên kết", linksN: "{0} liên kết",
    stopped: "Ứng dụng đã dừng. Hãy mở lại và dùng cửa sổ mới.",
    forClaude: "Tôi muốn: {0}\n\nTrên laptop của tôi có những công cụ sau. Hãy cho biết cái nào phù hợp và bắt đầu thế nào, trong hai ba dòng. Nếu không cái nào hợp thì nói thẳng và gợi ý cách đơn giản nhất.\n\n{1}",
  },
};
let lang = "en";
const t = (key, ...fill) => {
  const s = TEXTS[lang][key];
  return fill.reduce((text, value, i) => text.replaceAll(`{${i}}`, () => value), s);
};
const many = (n, key) => n === 1 ? t(key + "1") : t(key + "N", n);
function putTexts() {
  document.documentElement.lang = lang;
  for (const e of document.querySelectorAll("[data-t]")) e.textContent = t(e.dataset.t);
  for (const b of document.querySelectorAll("#langs button")) b.setAttribute("aria-pressed", b.dataset.lang === lang);
  for (const o of document.querySelectorAll("#days option")) o.textContent = t("d" + o.value);
  document.getElementById("ask").placeholder = t("askHint");
  for (const a of ["placeholder", "ariaLabel"]) document.getElementById("search")[a] = t("search");
  document.getElementById("check").ariaLabel = t("checkTitle");
  document.getElementById("map").ariaLabel = t("mapTitle");
}
