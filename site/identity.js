/* Catena hero: point at a question and its ring lights up. No storage, no network. */
(function () {
  "use strict";
  var hero = document.querySelector(".hero");
  var line = document.getElementById("ring-say");
  if (!hero || !line) return;
  var question = line.textContent;
  var SAY = {
    a: "The builds match byte for byte. That settles only the first question.",
    b: "The program read the clock in UTC before it worked out the local date. Both builds make the same mistake."
  };
  function ring(name) {
    if (name) hero.setAttribute("data-ring", name);
    else hero.removeAttribute("data-ring");
    line.textContent = name ? SAY[name] : question;
  }
  hero.querySelectorAll("a[data-ring]").forEach(function (link) {
    var name = link.getAttribute("data-ring");
    link.addEventListener("pointerenter", function () { ring(name); });
    link.addEventListener("focus", function () { ring(name); });
    link.addEventListener("pointerleave", function () { ring(""); });
    link.addEventListener("blur", function () { ring(""); });
  });
  hero.querySelectorAll(".ka,.kb").forEach(function (group) {
    var name = group.classList.contains("ka") ? "a" : "b";
    group.addEventListener("pointerenter", function () { ring(name); });
    group.addEventListener("click", function () { ring(name); });
    group.addEventListener("pointerleave", function () { ring(""); });
  });
})();
