use zed_extension_api::{self as zed, LanguageServerId, Result};

struct HeyListenExtension;

impl zed::Extension for HeyListenExtension {
    fn new() -> Self {
        HeyListenExtension
    }

    fn language_server_command(
        &mut self,
        _language_server_id: &LanguageServerId,
        // worktree: &zed::Worktree,
        _worktree: &zed::Worktree,
    ) -> Result<zed::Command> {
        // Look for the binary in PATH first
        // let path = worktree.which("hey-listen").ok_or_else(|| {
        //     "hey-listen binary not found in PATH. Please install it first.".to_string()
        // })?;

        Ok(zed::Command {
            command: "/Users/arturgalstyan/Workspace/hey-listen/hey-listen".to_string(),
            args: vec![],
            env: vec![],
        })
    }
}

zed::register_extension!(HeyListenExtension);
