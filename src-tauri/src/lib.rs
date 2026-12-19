use vdesktop::ShellConfig;

#[cfg(any(target_os = "android", target_os = "ios"))]
mod ffi {
    unsafe extern "C" {
        pub fn StartSeshat() -> i32;
        pub fn StopSeshat();
    }
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    #[allow(unused_mut)]
    let mut config = ShellConfig {
        app_name: "Seshat".to_string(),
        sidecar_binary: "seshat_server".to_string(),
        sidecar_env: "SESHAT_SIDECAR".to_string(),
        addr_prefix: "SESHAT_ADDR=".to_string(),
        error_prefix: "SESHAT_ERROR=".to_string(),
        window_size: (1200.0, 800.0),
        min_window_size: (350.0, 550.0),
        init_script: None,
        ..Default::default()
    };
    #[cfg(any(target_os = "android", target_os = "ios"))]
    {
        config.mobile_start = Some(ffi::StartSeshat);
        config.mobile_stop = Some(ffi::StopSeshat);
    }
    vdesktop::run::<tauri::Wry>(tauri::generate_context!(), config);
}
