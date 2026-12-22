(function () {
  "use strict";

  const state = {
    tabs: [],
    activeTabId: 0,
    config: null,
    strings: {},
    availableLanguages: ["en", "tr"],
    vaultStatus: "uninitialized",
    vaultRememberLocal: true,
    vaultMatches: [],
    vaultEntries: [],
    vaultAuthMode: "set",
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
    btnVault: document.getElementById("btn-vault"),
    vaultBadge: document.getElementById("vault-badge"),
    btnStar: document.getElementById("btn-star"),
    tabsList: document.getElementById("tabs-list"),
    btnNewTab: document.getElementById("btn-new-tab"),
    vaultBar: document.getElementById("vault-bar"),
    vaultPromptText: document.getElementById("vault-prompt-text"),
    btnVaultSave: document.getElementById("btn-vault-save"),
    btnVaultDismiss: document.getElementById("btn-vault-dismiss"),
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
    setDisableTranslate: document.getElementById("set-disable-translate"),
    setBrowserPassMgr: document.getElementById("set-browser-passmgr"),
    setEnableVault: document.getElementById("set-enable-vault"),
    setShowAddr: document.getElementById("set-show-addr"),
    setShowNav: document.getElementById("set-show-nav"),
    lblSetSingleTab: document.getElementById("lbl-set-single-tab"),
    lblSetAllowRunApp: document.getElementById("lbl-set-allow-runapp"),
    lblSetIgnoreCert: document.getElementById("lbl-set-ignore-cert"),
    lblSetShowCertWarn: document.getElementById("lbl-set-show-cert-warn"),
    lblSetDisableTranslate: document.getElementById("lbl-set-disable-translate"),
    lblSetBrowserPassMgr: document.getElementById("lbl-set-browser-passmgr"),
    lblSetEnableVault: document.getElementById("lbl-set-enable-vault"),
    lblSetVaultList: document.getElementById("lbl-set-vault-list"),
    valVaultStatus: document.getElementById("val-vault-status"),
    btnVaultMaster: document.getElementById("btn-vault-master"),
    vaultList: document.getElementById("vault-list"),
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

    modalVaultAuth: document.getElementById("modal-vault-auth"),
    vaultAuthTitle: document.getElementById("vault-auth-title"),
    vaultAuthCurrentRow: document.getElementById("vault-auth-current-row"),
    lblVaultAuthCurrent: document.getElementById("lbl-vault-auth-current"),
    vaultAuthCurrent: document.getElementById("vault-auth-current"),
    lblVaultAuthPass: document.getElementById("lbl-vault-auth-pass"),
    vaultAuthPass: document.getElementById("vault-auth-pass"),
    vaultAuthConfirmRow: document.getElementById("vault-auth-confirm-row"),
    lblVaultAuthConfirm: document.getElementById("lbl-vault-auth-confirm"),
    vaultAuthConfirm: document.getElementById("vault-auth-confirm"),
    vaultAuthRemember: document.getElementById("vault-auth-remember"),
    lblVaultAuthRemember: document.getElementById("lbl-vault-auth-remember"),
    vaultAuthError: document.getElementById("vault-auth-error"),
    btnVaultAuthOk: document.getElementById("btn-vault-auth-ok"),
    btnVaultAuthCancel: document.getElementById("btn-vault-auth-cancel"),

    modalVaultPicker: document.getElementById("modal-vault-picker"),
    vaultPickerTitle: document.getElementById("vault-picker-title"),
    vaultPickerSearch: document.getElementById("vault-picker-search"),
    lblPickerThisSite: document.getElementById("lbl-picker-this-site"),
    pickerMatchList: document.getElementById("picker-match-list"),
    lblPickerOtherSites: document.getElementById("lbl-picker-other-sites"),
    pickerOtherList: document.getElementById("picker-other-list"),
    btnPickerClose: document.getElementById("btn-picker-close"),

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

    modalUpdate: document.getElementById("modal-update"),
    updateModalTitle: document.getElementById("update-modal-title"),
    updateLeadText: document.getElementById("update-lead-text"),
    lblUpdateCurrent: document.getElementById("lbl-update-current"),
    valUpdateCurrent: document.getElementById("val-update-current"),
    lblUpdateNew: document.getElementById("lbl-update-new"),
    valUpdateNew: document.getElementById("val-update-new"),
    lblUpdateNotes: document.getElementById("lbl-update-notes"),
    valUpdateNotes: document.getElementById("val-update-notes"),
    updateStatusText: document.getElementById("update-status-text"),
    updateErrorText: document.getElementById("update-error-text"),
    btnUpdateLater: document.getElementById("btn-update-later"),
    btnUpdateManual: document.getElementById("btn-update-manual"),
    btnUpdateNow: document.getElementById("btn-update-now"),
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
    el.btnVault.title = t("BtnVaultFill");
    el.btnStar.title = t("BtnStar");
    el.btnVaultSave.textContent = t("SettingsSave");
    el.btnVaultDismiss.textContent = t("DlgNo");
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
    el.lblSetDisableTranslate.textContent = t("SettingsDisableTranslate");
    el.lblSetBrowserPassMgr.textContent = t("SettingsBrowserPassMgr");
    el.lblSetEnableVault.textContent = t("SettingsEnableRiaVault");
    el.lblSetVaultList.textContent = t("SettingsVaultList");
    el.lblVaultAuthCurrent.textContent = t("VaultLabelCurrent");
    el.lblVaultAuthPass.textContent = state.vaultAuthMode === "change" ? t("VaultLabelNew") : t("VaultLabelMaster");
    el.lblVaultAuthConfirm.textContent = t("VaultLabelConfirm");
    el.lblVaultAuthRemember.textContent = t("VaultLabelRememberPC");
    el.btnVaultAuthOk.textContent = t("DlgOk");
    el.btnVaultAuthCancel.textContent = t("DlgCancel");
    el.vaultPickerTitle.textContent = t("VaultPickerTitle");
    el.vaultPickerSearch.placeholder = t("VaultPickerSearch");
    el.lblPickerThisSite.textContent = t("VaultPickerThisSite");
    el.lblPickerOtherSites.textContent = t("VaultPickerOtherSites");
    el.btnPickerClose.textContent = t("AboutClose");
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
    const vaultEnabled = Boolean(state.config && state.config.enableRiaVault);
    const isLocked = state.vaultStatus === "locked";
    const matchCount = state.vaultMatches.length;
    const totalCount = state.vaultEntries.length;
    const showVaultBtn = vaultEnabled && (isLocked || totalCount > 0);
    el.btnVault.classList.toggle("hidden", !showVaultBtn);
    el.btnVault.classList.toggle("vault-locked", isLocked);
    el.btnVault.classList.toggle("vault-matched", !isLocked && matchCount > 0);
    el.vaultBadge.classList.toggle("hidden", isLocked || matchCount <= 1);
    el.vaultBadge.textContent = matchCount > 1 ? String(matchCount) : "";
    if (isLocked) {
      el.btnVault.title = t("BtnVaultUnlock");
    } else if (matchCount === 1) {
      el.btnVault.title = `${t("BtnVaultFill")} (${state.vaultMatches[0].username})`;
    } else {
      el.btnVault.title = t("BtnVaultPick");
    }
    if (state.activeModal === "settings") {
      renderVaultList();
    } else if (state.activeModal === "vaultPicker") {
      renderVaultPicker();
    }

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
    el.modalVaultAuth.classList.toggle("hidden", modalId !== "vaultAuth");
    el.modalVaultPicker.classList.toggle("hidden", modalId !== "vaultPicker");
    el.modalAbout.classList.toggle("hidden", modalId !== "about");
    el.modalUpdate.classList.toggle("hidden", modalId !== "update");
    postToGo({ action: "modalState", open: true });
  }

  function closeModal() {
    if (!state.activeModal) return;
    state.activeModal = null;
    el.modalOverlay.classList.add("hidden");
    el.modalStar.classList.add("hidden");
    el.modalSettings.classList.add("hidden");
    el.modalVaultAuth.classList.add("hidden");
    el.modalVaultPicker.classList.add("hidden");
    el.modalAbout.classList.add("hidden");
    el.modalUpdate.classList.add("hidden");
    postToGo({ action: "modalState", open: false });
    reportChromeHeight();
  }

  function openVaultPickerModal() {
    el.vaultPickerSearch.value = "";
    renderVaultPicker();
    openModal("vaultPicker");
    setTimeout(() => el.vaultPickerSearch.focus(), 30);
  }

  function renderVaultPicker() {
    const q = el.vaultPickerSearch.value.trim().toLowerCase();
    const matchesQuery = (e) =>
      !q ||
      String(e.username || "").toLowerCase().includes(q) ||
      String(e.siteKey || "").toLowerCase().includes(q);

    const matchSet = new Set(state.vaultMatches.map((m) => `${m.siteKey}|${m.username}`));
    const pageMatches = state.vaultMatches.filter(matchesQuery);
    const otherEntries = state.vaultEntries.filter((e) => !matchSet.has(`${e.siteKey}|${e.username}`) && matchesQuery(e));

    const buildRows = (container, list, emptyText) => {
      container.innerHTML = "";
      if (list.length === 0) {
        const empty = document.createElement("div");
        empty.className = "vault-empty";
        empty.textContent = emptyText;
        container.appendChild(empty);
        return;
      }
      list.forEach((entry) => {
        const row = document.createElement("div");
        row.className = "picker-row";
        row.innerHTML = `<div class="picker-meta"><span class="picker-user"></span><span class="picker-url"></span></div><button class="btn-sm btn-primary"></button>`;
        row.querySelector(".picker-user").textContent = entry.username || "(parola)";
        row.querySelector(".picker-url").textContent = entry.siteKey;
        const fillBtn = row.querySelector("button");
        fillBtn.textContent = t("VaultPickerFillBtn");
        const doFill = (ev) => {
          ev.stopPropagation();
          closeModal();
          postToGo({ action: "vaultFill", url: entry.siteKey, name: entry.username });
        };
        row.addEventListener("click", doFill);
        fillBtn.addEventListener("click", doFill);
        container.appendChild(row);
      });
    };

    buildRows(el.pickerMatchList, pageMatches, t("VaultPickerNoneForPage"));
    el.lblPickerOtherSites.classList.toggle("hidden", otherEntries.length === 0 && !q);
    el.pickerOtherList.classList.toggle("hidden", otherEntries.length === 0 && !q);
    if (otherEntries.length > 0 || q) {
      buildRows(el.pickerOtherList, otherEntries, t("SettingsVaultEmpty"));
    }
  }

  function openVaultAuthModal(mode) {
    state.vaultAuthMode = mode;
    el.vaultAuthError.classList.add("hidden");
    el.vaultAuthCurrent.value = "";
    el.vaultAuthPass.value = "";
    el.vaultAuthConfirm.value = "";
    el.vaultAuthRemember.checked = state.vaultRememberLocal !== false;
    const isChange = mode === "change";
    const isSet = mode === "set" || isChange;
    el.vaultAuthTitle.textContent = isChange
      ? t("VaultModalChangeTitle")
      : (mode === "set" ? t("VaultModalSetTitle") : t("VaultModalUnlockTitle"));
    el.lblVaultAuthPass.textContent = isChange ? t("VaultLabelNew") : t("VaultLabelMaster");
    el.vaultAuthCurrentRow.classList.toggle("hidden", !isChange);
    el.vaultAuthConfirmRow.classList.toggle("hidden", !isSet);
    openModal("vaultAuth");
    setTimeout(() => (isChange ? el.vaultAuthCurrent : el.vaultAuthPass).focus(), 30);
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
    el.setDisableTranslate.checked = Boolean(state.config.disableTranslate);
    el.setBrowserPassMgr.checked = Boolean(state.config.browserPasswordManager);
    el.setEnableVault.checked = Boolean(state.config.enableRiaVault);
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
    renderVaultList();
    openModal("settings");
  }

  function renderVaultList() {
    if (state.vaultStatus === "locked") {
      el.valVaultStatus.textContent = "— " + t("VaultStatusLocked");
      el.btnVaultMaster.textContent = t("VaultBtnUnlock");
    } else if (state.vaultStatus === "unlocked") {
      el.valVaultStatus.textContent = "— " + t("VaultStatusUnlocked");
      el.btnVaultMaster.textContent = t("VaultBtnSetMaster");
    } else {
      el.valVaultStatus.textContent = "— " + t("VaultStatusUninit");
      el.btnVaultMaster.textContent = t("VaultBtnSetMaster");
    }
    el.vaultList.innerHTML = "";
    if (state.vaultStatus === "locked") {
      const empty = document.createElement("div");
      empty.className = "vault-empty";
      empty.textContent = t("VaultStatusLocked");
      el.vaultList.appendChild(empty);
      return;
    }
    if (!state.vaultEntries || state.vaultEntries.length === 0) {
      const empty = document.createElement("div");
      empty.className = "vault-empty";
      empty.textContent = t("SettingsVaultEmpty");
      el.vaultList.appendChild(empty);
      return;
    }
    state.vaultEntries.forEach((entry) => {
      const row = document.createElement("div");
      row.className = "starred-row";
      const nameSpan = document.createElement("span");
      nameSpan.className = "s-name";
      nameSpan.textContent = entry.username || "(parola)";
      const urlSpan = document.createElement("span");
      urlSpan.className = "s-url";
      urlSpan.textContent = entry.siteKey;
      const delBtn = document.createElement("button");
      delBtn.className = "btn-sm btn-danger";
      delBtn.textContent = t("SettingsRemove");
      delBtn.addEventListener("click", (e) => {
        e.stopPropagation();
        postToGo({ action: "vaultDelete", url: entry.siteKey, name: entry.username });
      });
      row.appendChild(nameSpan);
      row.appendChild(urlSpan);
      row.appendChild(delBtn);
      el.vaultList.appendChild(row);
    });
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
  el.btnVault.addEventListener("click", () => {
    if (state.vaultStatus === "locked") {
      openVaultAuthModal("unlock");
      return;
    }
    if (state.vaultMatches.length === 1) {
      const first = state.vaultMatches[0];
      postToGo({ action: "vaultFill", url: first.siteKey, name: first.username });
      return;
    }
    openVaultPickerModal();
  });
  el.vaultPickerSearch.addEventListener("input", renderVaultPicker);
  el.btnVaultMaster.addEventListener("click", () => {
    if (state.vaultStatus === "locked") {
      openVaultAuthModal("unlock");
    } else if (state.vaultStatus === "unlocked") {
      openVaultAuthModal("change");
    } else {
      openVaultAuthModal("set");
    }
  });
  function submitVaultAuth() {
    const currentPass = el.vaultAuthCurrent.value;
    const pass = el.vaultAuthPass.value;
    const isChange = state.vaultAuthMode === "change";
    const isSetOrChange = state.vaultAuthMode === "set" || isChange;
    if (isChange && !currentPass) {
      el.vaultAuthError.textContent = t("VaultErrCurrentEmpty");
      el.vaultAuthError.classList.remove("hidden");
      el.vaultAuthCurrent.focus();
      return;
    }
    if (!pass.trim()) {
      el.vaultAuthError.textContent = t("VaultErrEmpty");
      el.vaultAuthError.classList.remove("hidden");
      el.vaultAuthPass.focus();
      return;
    }
    if (isSetOrChange && pass !== el.vaultAuthConfirm.value) {
      el.vaultAuthError.textContent = t("VaultErrMismatch");
      el.vaultAuthError.classList.remove("hidden");
      el.vaultAuthConfirm.focus();
      return;
    }
    el.vaultAuthError.classList.add("hidden");
    postToGo({
      action: isSetOrChange ? "vaultSetMaster" : "vaultUnlock",
      currentPassword: currentPass,
      password: pass,
      rememberLocal: el.vaultAuthRemember.checked,
    });
  }
  el.btnVaultAuthOk.addEventListener("click", submitVaultAuth);
  el.vaultAuthCurrent.addEventListener("keydown", (e) => {
    if (e.key === "Enter") el.vaultAuthPass.focus();
  });
  el.vaultAuthPass.addEventListener("keydown", (e) => {
    if (e.key === "Enter") {
      if (state.vaultAuthMode === "set" || state.vaultAuthMode === "change") el.vaultAuthConfirm.focus();
      else submitVaultAuth();
    }
  });
  el.vaultAuthConfirm.addEventListener("keydown", (e) => {
    if (e.key === "Enter") submitVaultAuth();
  });
  el.btnVaultSave.addEventListener("click", () => {
    el.vaultBar.classList.add("hidden");
    reportChromeHeight();
    postToGo({ action: "vaultSaveAccept" });
  });
  el.btnVaultDismiss.addEventListener("click", () => {
    el.vaultBar.classList.add("hidden");
    reportChromeHeight();
    postToGo({ action: "vaultSaveDismiss" });
  });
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
      disableTranslate: el.setDisableTranslate.checked,
      browserPasswordManager: el.setBrowserPassMgr.checked,
      enableRiaVault: el.setEnableVault.checked,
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
          state.vaultStatus = msg.vaultStatus || "uninitialized";
          state.vaultRememberLocal = msg.vaultRememberLocal !== false;
          state.vaultMatches = msg.vaultMatches || [];
          state.vaultEntries = msg.vaultEntries || [];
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
        case "openUpdate": {
          const u = msg.update || {};
          state.updateUrl = u.htmlUrl || "https://github.com/Riasoftapp/RiaBrowser-go/releases/latest";
          el.updateModalTitle.textContent = t("UpdateTitle");
          el.updateLeadText.textContent = u.writable === false ? t("UpdateNotWritable") : t("UpdateAvailable");
          el.lblUpdateCurrent.textContent = t("UpdateCurrentVer");
          el.valUpdateCurrent.textContent = "v" + (u.currentVersion || state.appVersion || "");
          el.lblUpdateNew.textContent = t("UpdateNewVer");
          el.valUpdateNew.textContent = "v" + (u.latestVersion || "");
          el.lblUpdateNotes.textContent = t("UpdateNotes");
          el.valUpdateNotes.textContent = u.releaseNotes || "-";
          el.btnUpdateLater.textContent = t("UpdateBtnLater");
          el.btnUpdateManual.textContent = t("UpdateBtnManual");
          el.btnUpdateNow.textContent = t("UpdateBtnNow");
          el.btnUpdateNow.disabled = false;
          el.updateStatusText.classList.add("hidden");
          el.updateErrorText.classList.add("hidden");
          el.btnUpdateNow.classList.toggle("hidden", u.writable === false);
          el.btnUpdateManual.classList.toggle("hidden", u.writable !== false);
          openModal("update");
          break;
        }
        case "updateStatus":
          if (msg.busy) {
            el.updateStatusText.textContent = msg.message || t("UpdateDownloading");
            el.updateStatusText.classList.remove("hidden");
            el.updateErrorText.classList.add("hidden");
            el.btnUpdateNow.disabled = true;
          } else {
            el.updateStatusText.classList.add("hidden");
            el.btnUpdateNow.disabled = false;
            if (msg.error) {
              el.updateErrorText.textContent = msg.error;
              el.updateErrorText.classList.remove("hidden");
              el.btnUpdateManual.classList.remove("hidden");
            }
          }
          break;
        case "focusAddressBar":
          el.urlInput.focus();
          el.urlInput.select();
          break;
        case "toast":
          showToast(msg.message || "", msg.level || "ok");
          break;
        case "vaultPrompt":
          el.vaultPromptText.textContent = `${t("VaultPromptSave")} (${msg.username || "-"} — ${msg.siteKey || ""})`;
          el.vaultBar.classList.remove("hidden");
          reportChromeHeight();
          break;
        case "openVaultUnlock":
          openVaultAuthModal("unlock");
          break;
        case "openVaultSetMaster":
          openVaultAuthModal("set");
          break;
        case "vaultAuthResult":
          if (msg.ok) {
            closeModal();
          } else {
            el.vaultAuthError.textContent = msg.error || t("VaultErrWrong");
            el.vaultAuthError.classList.remove("hidden");
            el.vaultAuthPass.focus();
            el.vaultAuthPass.select();
          }
          break;
      }
    });
  }

  postToGo({ action: "ready" });

  el.btnUpdateNow.addEventListener("click", () => {
    postToGo({ action: "applyUpdate" });
  });
  el.btnUpdateManual.addEventListener("click", () => {
    postToGo({ action: "openExternalUrl", url: state.updateUrl || "https://github.com/Riasoftapp/RiaBrowser-go/releases/latest" });
    closeModal();
  });
})();
