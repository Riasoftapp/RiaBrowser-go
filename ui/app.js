(function () {
  "use strict";

  const state = {
    tabs: [],
    activeTabId: 0,
    config: null,
    strings: {},
    availableLanguages: ["en", "tr"],
    fullscreen: false,
    appVersion: "1.0.0",
    webView2Version: "",
    webView2Download: "https://developer.microsoft.com/en-us/microsoft-edge/webview2/#download",
    activeModal: null,
    draftSites: [],
    selectedSiteIndex: -1,
    editingSiteIndex: -1,
    toastTimer: null,
  };

  const el = {
    chromeRoot: document.getElementById("chrome-root"),
    navBar: document.getElementById("nav-bar"),
    navControls: document.getElementById("nav-controls"),
    addressGroup: document.getElementById("address-group"),
    btnHome: document.getElementById("btn-home"),
    btnBack: document.getElementById("btn-back"),
    btnForward: document.getElementById("btn-forward"),
    btnReload: document.getElementById("btn-reload"),
    urlInput: document.getElementById("url-input"),
    btnGo: document.getElementById("btn-go"),
    btnStar: document.getElementById("btn-star"),
    tabsList: document.getElementById("tabs-list"),
    btnNewTab: document.getElementById("btn-new-tab"),
    toastBar: document.getElementById("toast-bar"),

    modalOverlay: document.getElementById("modal-overlay"),
    modalStar: document.getElementById("modal-star"),
    starModalTitle: document.getElementById("star-modal-title"),
    lblStarName: document.getElementById("lbl-star-name"),
    lblStarUrl: document.getElementById("lbl-star-url"),
    starNameInput: document.getElementById("star-name-input"),
    starUrlInput: document.getElementById("star-url-input"),
    starError: document.getElementById("star-error"),
    btnStarOk: document.getElementById("btn-star-ok"),
    btnStarCancel: document.getElementById("btn-star-cancel"),

    modalSettings: document.getElementById("modal-settings"),
    settingsModalTitle: document.getElementById("settings-modal-title"),
    lblSetStartup: document.getElementById("lbl-set-startup"),
    lblSetLanguage: document.getElementById("lbl-set-language"),
    setStartUrl: document.getElementById("set-start-url"),
    setLanguage: document.getElementById("set-language"),
    setSingleTab: document.getElementById("set-single-tab"),
    setAllowRunApp: document.getElementById("set-allow-runapp"),
    setIgnoreCert: document.getElementById("set-ignore-cert"),
    setShowCertWarn: document.getElementById("set-show-cert-warn"),
    setShowAddr: document.getElementById("set-show-addr"),
    setShowNav: document.getElementById("set-show-nav"),
    lblSetSingleTab: document.getElementById("lbl-set-single-tab"),
    lblSetAllowRunApp: document.getElementById("lbl-set-allow-runapp"),
    lblSetIgnoreCert: document.getElementById("lbl-set-ignore-cert"),
    lblSetShowCertWarn: document.getElementById("lbl-set-show-cert-warn"),
    lblSetShowAddr: document.getElementById("lbl-set-show-addr"),
    lblSetShowNav: document.getElementById("lbl-set-show-nav"),
    lblSetStarred: document.getElementById("lbl-set-starred"),
    btnSiteAdd: document.getElementById("btn-site-add"),
    btnSiteEdit: document.getElementById("btn-site-edit"),
    btnSiteRemove: document.getElementById("btn-site-remove"),
    siteEditor: document.getElementById("site-editor"),
    siteEditName: document.getElementById("site-edit-name"),
    siteEditUrl: document.getElementById("site-edit-url"),
    btnSiteApply: document.getElementById("btn-site-apply"),
    btnSiteCancel: document.getElementById("btn-site-cancel"),
    starredList: document.getElementById("starred-list"),
    btnSettingsSave: document.getElementById("btn-settings-save"),
    btnSettingsCancel: document.getElementById("btn-settings-cancel"),

    modalAbout: document.getElementById("modal-about"),
    aboutModalTitle: document.getElementById("about-modal-title"),
    lblAboutVersion: document.getElementById("lbl-about-version"),
    valAboutVersion: document.getElementById("val-about-version"),
    lblAboutPortable: document.getElementById("lbl-about-portable"),
    valAboutPortable: document.getElementById("val-about-portable"),
    lblAboutZeroCache: document.getElementById("lbl-about-zerocache"),
    valAboutZeroCache: document.getElementById("val-about-zerocache"),
    lblAboutWv2: document.getElementById("lbl-about-wv2"),
    valAboutWv2: document.getElementById("val-about-wv2"),
    aboutWv2Link: document.getElementById("about-wv2-link"),
    btnAboutClose: document.getElementById("btn-about-close"),
  };

  function t(key) {
    return state.strings[key] || key;
  }

  function postToGo(payload) {
    if (window.chrome && window.chrome.webview) {
      window.chrome.webview.postMessage(JSON.stringify(payload));
    }
  }

  function reportChromeHeight() {
    if (state.activeModal) return;
    requestAnimationFrame(() => {
      const h = Math.ceil(el.chromeRoot.getBoundingClientRect().height * (window.devicePixelRatio || 1));
      if (h > 0) {
        postToGo({ action: "chromeHeight", height: h });
      }
    });
  }

  function activeTab() {
    return state.tabs.find((tab) => tab.id === state.activeTabId) || null;
  }

  function normalizeCompare(u) {
    return String(u || "").trim().toLowerCase().replace(/\/+$/, "");
  }

  function isCurrentUrlStarred(url) {
    if (!state.config || !Array.isArray(state.config.starredSites)) return false;
    const norm = normalizeCompare(url);
    return norm !== "" && state.config.starredSites.some((s) => normalizeCompare(s.url) === norm);
  }

  function applyStrings() {
    el.btnHome.title = t("BtnStartup");
    el.btnBack.title = t("BtnBack");
    el.btnForward.title = t("BtnForward");
    el.btnReload.title = t("BtnReload");
    el.btnGo.textContent = t("BtnGo");
    el.btnStar.title = t("BtnStar");
    el.urlInput.placeholder = t("UrlPlaceholder");
    el.btnNewTab.title = t("TabNew");

    el.starModalTitle.textContent = t("StarTitle");
    el.lblStarName.textContent = t("StarLabel");
    el.lblStarUrl.textContent = t("StarUrlLabel");
    el.btnStarOk.textContent = t("DlgOk");
    el.btnStarCancel.textContent = t("DlgCancel");

    el.settingsModalTitle.textContent = t("SettingsTitle");
    el.lblSetStartup.textContent = t("SettingsStartup");
    el.lblSetLanguage.textContent = t("SettingsLanguage");
    el.lblSetSingleTab.textContent = t("SettingsSingleTab");
    el.lblSetAllowRunApp.textContent = t("SettingsAllowRunApp");
    el.lblSetIgnoreCert.textContent = t("SettingsIgnoreCert");
    el.lblSetShowCertWarn.textContent = t("SettingsShowCertWarn");
    el.lblSetShowAddr.textContent = t("SettingsShowAddr");
    el.lblSetShowNav.textContent = t("SettingsShowNav");
    el.lblSetStarred.textContent = t("SettingsStarred");
    el.btnSiteAdd.textContent = t("SettingsAdd");
    el.btnSiteEdit.textContent = t("SettingsEdit");
    el.btnSiteRemove.textContent = t("SettingsRemove");
    el.siteEditName.placeholder = t("SettingsSiteName");
    el.siteEditUrl.placeholder = t("SettingsSiteUrl");
    el.btnSiteApply.textContent = t("DlgOk");
    el.btnSiteCancel.textContent = t("DlgCancel");
    el.btnSettingsSave.textContent = t("SettingsSave");
    el.btnSettingsCancel.textContent = t("SettingsCancel");

    el.aboutModalTitle.textContent = t("AboutTitle");
    el.lblAboutVersion.textContent = t("AboutVersion");
    el.lblAboutPortable.textContent = t("AboutMode");
    el.lblAboutZeroCache.textContent = "Zero-Cache";
    el.lblAboutWv2.textContent = t("AboutWebView2");
    el.valAboutVersion.textContent = state.appVersion;
    el.valAboutPortable.textContent = t("AboutPortable");
    el.valAboutZeroCache.textContent = t("AboutZeroCache");
    el.valAboutWv2.textContent = `${t("AboutWebView2Active")} (${state.webView2Version})`;
    el.aboutWv2Link.textContent = t("AboutDownload");
    el.btnAboutClose.textContent = t("AboutClose");
  }

  function renderChrome() {
    if (state.config) {
      const showNav = Boolean(state.config.showNavigationBar);
      const showAddr = Boolean(state.config.showAddressBar);
      el.navControls.classList.toggle("hidden", !showNav);
      el.addressGroup.classList.toggle("hidden", !showAddr);
      el.navBar.classList.toggle("hidden", !showNav && !showAddr);
    }

    const tab = activeTab();
    el.btnBack.disabled = !tab || !tab.canGoBack;
    el.btnForward.disabled = !tab || !tab.canGoForward;
    el.btnReload.classList.toggle("spinning", Boolean(tab && tab.loading));

    if (tab && document.activeElement !== el.urlInput) {
      el.urlInput.value = (tab.url && tab.url.toLowerCase() !== "about:blank") ? tab.url : "";
    }
    el.btnStar.classList.toggle("starred", Boolean(tab && isCurrentUrlStarred(tab.url)));

    renderTabs();
    reportChromeHeight();
  }

  function renderTabs() {
    el.tabsList.innerHTML = "";
    for (const tab of state.tabs) {
      const item = document.createElement("div");
      item.className = "tab-item" + (tab.id === state.activeTabId ? " active" : "");
      item.title = tab.url ? `${tab.title}\n${tab.url}` : tab.title;

      if (tab.loading) {
        const dot = document.createElement("span");
        dot.className = "tab-dot";
        item.appendChild(dot);
      }

      const titleSpan = document.createElement("span");
      titleSpan.className = "tab-title";
      titleSpan.textContent = tab.title || t("TabNew");
      item.appendChild(titleSpan);

      const closeBtn = document.createElement("button");
      closeBtn.className = "tab-close";
      closeBtn.innerHTML = "&times;";
      closeBtn.title = t("MenuTabClose");
      closeBtn.addEventListener("click", (e) => {
        e.stopPropagation();
        postToGo({ action: "closeTab", tabId: tab.id });
      });
      item.appendChild(closeBtn);

      item.addEventListener("click", () => {
        postToGo({ action: "selectTab", tabId: tab.id });
      });

      item.addEventListener("auxclick", (e) => {
        if (e.button === 1) {
          e.preventDefault();
          postToGo({ action: "closeTab", tabId: tab.id });
        }
      });

      item.addEventListener("contextmenu", (e) => {
        e.preventDefault();
        postToGo({ action: "tabContextMenu", tabId: tab.id });
      });

      el.tabsList.appendChild(item);
    }
  }

  function showToast(message, level) {
    el.toastBar.textContent = message;
    el.toastBar.className = "toast-bar" + (level === "warn" ? " warn" : "");
    reportChromeHeight();
    if (state.toastTimer) clearTimeout(state.toastTimer);
    state.toastTimer = setTimeout(() => {
      el.toastBar.classList.add("hidden");
      reportChromeHeight();
    }, 3800);
  }

  function openModal(modalId) {
    state.activeModal = modalId;
    el.modalOverlay.classList.remove("hidden");
    el.modalStar.classList.toggle("hidden", modalId !== "star");
    el.modalSettings.classList.toggle("hidden", modalId !== "settings");
    el.modalAbout.classList.toggle("hidden", modalId !== "about");
    postToGo({ action: "modalState", open: true });
  }

  function closeModal() {
    if (!state.activeModal) return;
    state.activeModal = null;
    el.modalOverlay.classList.add("hidden");
    el.modalStar.classList.add("hidden");
    el.modalSettings.classList.add("hidden");
    el.modalAbout.classList.add("hidden");
    postToGo({ action: "modalState", open: false });
    reportChromeHeight();
  }

  function openQuickStarModal() {
    const tab = activeTab();
    el.starError.classList.add("hidden");
    el.starNameInput.value = tab ? (tab.title || "") : "";
    el.starUrlInput.value = tab ? (tab.url || "") : "";
    openModal("star");
    setTimeout(() => {
      el.starNameInput.focus();
      el.starNameInput.select();
    }, 30);
  }

  function openSettingsModal() {
    if (!state.config) return;
    el.setStartUrl.value = state.config.startUrl || "";
    el.setSingleTab.checked = Boolean(state.config.singleTabMode);
    el.setAllowRunApp.checked = Boolean(state.config.allowRunApp);
    el.setIgnoreCert.checked = Boolean(state.config.ignoreCertificateErrors);
    el.setShowCertWarn.checked = Boolean(state.config.showCertificateWarning);
    el.setShowAddr.checked = Boolean(state.config.showAddressBar);
    el.setShowNav.checked = Boolean(state.config.showNavigationBar);

    el.setLanguage.innerHTML = "";
    for (const code of state.availableLanguages) {
      const opt = document.createElement("option");
      opt.value = code;
      opt.textContent = code.toUpperCase();
      if (code === state.config.language) opt.selected = true;
      el.setLanguage.appendChild(opt);
    }

    state.draftSites = (state.config.starredSites || []).map((s) => ({ name: s.name, url: s.url }));
    state.selectedSiteIndex = -1;
    state.editingSiteIndex = -1;
    el.siteEditor.classList.add("hidden");
    renderDraftSites();
    openModal("settings");
  }

  function renderDraftSites() {
    el.starredList.innerHTML = "";
    state.draftSites.forEach((site, idx) => {
      const row = document.createElement("div");
      row.className = "starred-row" + (idx === state.selectedSiteIndex ? " selected" : "");
      row.innerHTML = `<span class="s-name"></span><span class="s-url"></span>`;
      row.querySelector(".s-name").textContent = site.name;
      row.querySelector(".s-url").textContent = site.url;
      row.addEventListener("click", () => {
        state.selectedSiteIndex = idx;
        renderDraftSites();
      });
      row.addEventListener("dblclick", () => {
        state.selectedSiteIndex = idx;
        beginEditSite(idx);
      });
      el.starredList.appendChild(row);
    });
    const hasSelection = state.selectedSiteIndex >= 0 && state.selectedSiteIndex < state.draftSites.length;
    el.btnSiteEdit.disabled = !hasSelection;
    el.btnSiteRemove.disabled = !hasSelection;
  }

  function beginEditSite(idx) {
    state.editingSiteIndex = idx;
    if (idx >= 0 && idx < state.draftSites.length) {
      el.siteEditName.value = state.draftSites[idx].name;
      el.siteEditUrl.value = state.draftSites[idx].url;
    } else {
      el.siteEditName.value = "";
      el.siteEditUrl.value = "http://localhost/";
    }
    el.siteEditor.classList.remove("hidden");
    el.siteEditName.focus();
  }

  // Event wiring
  el.btnHome.addEventListener("click", () => postToGo({ action: "home" }));
  el.btnBack.addEventListener("click", () => postToGo({ action: "back" }));
  el.btnForward.addEventListener("click", () => postToGo({ action: "forward" }));
  el.btnReload.addEventListener("click", () => postToGo({ action: "reload" }));
  el.btnNewTab.addEventListener("click", () => postToGo({ action: "newTab" }));
  el.btnStar.addEventListener("click", openQuickStarModal);

  function submitAddress() {
    const u = el.urlInput.value.trim();
    if (u) {
      el.urlInput.blur();
      postToGo({ action: "navigate", url: u });
    }
  }

  el.btnGo.addEventListener("click", submitAddress);
  el.urlInput.addEventListener("keydown", (e) => {
    if (e.key === "Enter") {
      e.preventDefault();
      submitAddress();
    }
  });
  el.urlInput.addEventListener("focus", () => el.urlInput.select());

  document.querySelectorAll("[data-close-modal]").forEach((btn) => {
    btn.addEventListener("click", closeModal);
  });

  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && state.activeModal) {
      closeModal();
    }
  });

  // Quick Star submit
  function submitStar() {
    const name = el.starNameInput.value.trim();
    const url = el.starUrlInput.value.trim();
    if (!name) {
      el.starError.textContent = t("StarNameEmpty");
      el.starError.classList.remove("hidden");
      el.starNameInput.focus();
      return;
    }
    postToGo({ action: "addStar", name, url });
    closeModal();
  }
  el.btnStarOk.addEventListener("click", submitStar);
  el.starNameInput.addEventListener("keydown", (e) => {
    if (e.key === "Enter") submitStar();
  });

  // Settings starred sites editor
  el.btnSiteAdd.addEventListener("click", () => beginEditSite(-1));
  el.btnSiteEdit.addEventListener("click", () => {
    if (state.selectedSiteIndex >= 0) beginEditSite(state.selectedSiteIndex);
  });
  el.btnSiteRemove.addEventListener("click", () => {
    if (state.selectedSiteIndex >= 0) {
      state.draftSites.splice(state.selectedSiteIndex, 1);
      state.selectedSiteIndex = -1;
      el.siteEditor.classList.add("hidden");
      renderDraftSites();
    }
  });
  el.btnSiteCancel.addEventListener("click", () => {
    el.siteEditor.classList.add("hidden");
  });
  el.btnSiteApply.addEventListener("click", () => {
    const name = el.siteEditName.value.trim();
    const url = el.siteEditUrl.value.trim();
    if (!name || !url) return;
    if (state.editingSiteIndex >= 0) {
      state.draftSites[state.editingSiteIndex] = { name, url };
    } else {
      state.draftSites.push({ name, url });
      state.selectedSiteIndex = state.draftSites.length - 1;
    }
    el.siteEditor.classList.add("hidden");
    renderDraftSites();
  });

  // Save Settings
  el.btnSettingsSave.addEventListener("click", () => {
    const cfg = {
      startUrl: el.setStartUrl.value.trim(),
      singleTabMode: el.setSingleTab.checked,
      language: el.setLanguage.value,
      allowRunApp: el.setAllowRunApp.checked,
      ignoreCertificateErrors: el.setIgnoreCert.checked,
      showCertificateWarning: el.setShowCertWarn.checked,
      showAddressBar: el.setShowAddr.checked,
      showNavigationBar: el.setShowNav.checked,
      starredSites: state.draftSites,
    };
    state.activeModal = null;
    el.modalOverlay.classList.add("hidden");
    el.modalSettings.classList.add("hidden");
    postToGo({ action: "saveSettings", config: cfg });
  });

  // About external download link
  el.aboutWv2Link.addEventListener("click", (e) => {
    e.preventDefault();
    postToGo({ action: "openExternalUrl", url: state.webView2Download });
  });

  window.addEventListener("resize", reportChromeHeight);

  // Incoming messages from Go host
  if (window.chrome && window.chrome.webview) {
    window.chrome.webview.addEventListener("message", (event) => {
      let msg;
      try {
        msg = typeof event.data === "string" ? JSON.parse(event.data) : event.data;
      } catch (_) {
        return;
      }
      if (!msg || !msg.type) return;

      switch (msg.type) {
        case "state":
          state.tabs = msg.tabs || [];
          state.activeTabId = msg.activeTabId || 0;
          state.config = msg.config || state.config;
          state.strings = msg.strings || state.strings;
          state.availableLanguages = msg.availableLanguages || state.availableLanguages;
          state.fullscreen = Boolean(msg.fullscreen);
          state.appVersion = msg.appVersion || state.appVersion;
          state.webView2Version = msg.webView2Version || state.webView2Version;
          state.webView2Download = msg.webView2Download || state.webView2Download;
          applyStrings();
          renderChrome();
          break;
        case "openSettings":
          openSettingsModal();
          break;
        case "openAbout":
          openModal("about");
          break;
        case "focusAddressBar":
          el.urlInput.focus();
          el.urlInput.select();
          break;
        case "toast":
          showToast(msg.message || "", msg.level || "ok");
          break;
      }
    });
  }

  postToGo({ action: "ready" });
})();
