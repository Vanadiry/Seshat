fn main() {
    let config = vbuild_go::Config::new("seshat_server", Some("seshat"));
    vbuild_go::build_desktop(&config);
    tauri_build::build();
    vbuild_go::build_mobile(&config);
}
