//! Checks the map editing against the Detroit saves: the same turn before and
//! after an English explorer found diamonds in Detroit.

use std::fs;
use std::path::PathBuf;
use std::process::Command;

use imp::save::{MAP_HEIGHT, MAP_WIDTH, Save};

/// The Detroit tile, counted from 0 at the top left.
const DETROIT: (usize, usize) = (24, 23);

fn example_path(file: &str) -> PathBuf {
    PathBuf::from(env!("CARGO_MANIFEST_DIR"))
        .join("examples")
        .join(file)
}

fn load(file: &str) -> Save {
    Save::from_bytes(fs::read(example_path(file)).unwrap()).unwrap()
}

#[test]
fn prospecting_detroit_sets_the_english_bit() {
    let before = load("detroit-before-prospecting.imp");
    let after = load("detroit-after-prospecting.imp");
    let england = before.player().unwrap().clone();
    assert_eq!(england.name, "England");
    let (row, column) = DETROIT;
    assert!(!before.is_prospected(&england, row, column).unwrap());
    assert!(after.is_prospected(&england, row, column).unwrap());
}

#[test]
fn finds_the_map_in_every_example() {
    for file in [
        "slot0.imp",
        "slot1.imp",
        "slot2.imp",
        "slot3.imp",
        "slot0-explored.imp",
        "detroit-before-prospecting.imp",
        "detroit-after-prospecting.imp",
        "cuzco-before-exploring.imp",
        "cuzco-after-exploring.imp",
    ] {
        let save = load(file);
        let player = save.player().unwrap();
        assert!(save.is_prospected(player, 0, 0).is_ok(), "{file}");
    }
}

#[test]
fn reveal_prospects_every_tile_england_had_and_changes_nothing_else() {
    let original = fs::read(example_path("detroit-before-prospecting.imp")).unwrap();
    let mut save = Save::from_bytes(original.clone()).unwrap();
    let after = load("detroit-after-prospecting.imp");
    let england = save.player().unwrap().clone();

    let changed = save.reveal_resources(&england).unwrap();
    assert!(changed > 300, "only {changed} tiles changed");

    for row in 0..MAP_HEIGHT {
        for column in 0..MAP_WIDTH {
            if after.is_prospected(&england, row, column).unwrap() {
                assert!(
                    save.is_prospected(&england, row, column).unwrap(),
                    "{row},{column}"
                );
            }
        }
    }

    // Tiles explorers cannot prospect are left as they were.
    let before = load("detroit-before-prospecting.imp");
    let mut prospectable = 0;
    for row in 0..MAP_HEIGHT {
        for column in 0..MAP_WIDTH {
            if save.is_prospectable(row, column).unwrap() {
                prospectable += 1;
                assert!(save.is_prospected(&england, row, column).unwrap());
            } else {
                assert_eq!(
                    save.is_prospected(&england, row, column).unwrap(),
                    before.is_prospected(&england, row, column).unwrap(),
                    "{row},{column}"
                );
            }
        }
    }
    assert!(prospectable > 500, "only {prospectable} prospectable tiles");
    assert!(save.is_prospectable(DETROIT.0, DETROIT.1).unwrap());

    // Only the prospecting bytes change, and only by setting England's bit.
    let diffs: Vec<usize> = (0..original.len())
        .filter(|&i| original[i] != save.bytes()[i])
        .collect();
    assert_eq!(diffs.len(), changed);
    for i in diffs {
        assert_eq!(save.bytes()[i], original[i] | 0x02, "byte {i:#x}");
    }

    // Revealing twice changes nothing more.
    assert_eq!(save.reveal_resources(&england).unwrap(), 0);
}

#[test]
fn command_line_reveal() {
    let dir = std::env::temp_dir().join(format!("imp-test-reveal-{}", std::process::id()));
    fs::create_dir_all(&dir).unwrap();
    let file = dir.join("detroit.imp");
    fs::copy(example_path("detroit-before-prospecting.imp"), &file).unwrap();

    let out = Command::new(env!("CARGO_BIN_EXE_imp"))
        .args(["reveal", file.to_str().unwrap()])
        .output()
        .unwrap();
    assert!(
        out.status.success(),
        "{}",
        String::from_utf8_lossy(&out.stderr)
    );
    assert_eq!(
        fs::read(dir.join("detroit.imp.bak")).unwrap(),
        fs::read(example_path("detroit-before-prospecting.imp")).unwrap()
    );
    let save = Save::from_bytes(fs::read(&file).unwrap()).unwrap();
    let england = save.player().unwrap();
    assert!(save.is_prospected(england, DETROIT.0, DETROIT.1).unwrap());

    fs::remove_dir_all(&dir).unwrap();
}

/// Two tiles near Cuzco that an English explorer uncovered.
const CUZCO: [(usize, usize); 2] = [(21, 19), (21, 20)];

#[test]
fn exploring_near_cuzco_uncovers_tiles_for_england() {
    let before = load("cuzco-before-exploring.imp");
    let after = load("cuzco-after-exploring.imp");
    let england = before.player().unwrap().clone();
    for (row, column) in CUZCO {
        assert!(before.is_hidden(&england, row, column).unwrap());
        assert!(!after.is_hidden(&england, row, column).unwrap());
    }
}

#[test]
fn explore_uncovers_every_tile_and_changes_nothing_else() {
    let original = fs::read(example_path("cuzco-before-exploring.imp")).unwrap();
    let mut save = Save::from_bytes(original.clone()).unwrap();
    let england = save.player().unwrap().clone();

    let changed = save.explore_map(&england).unwrap();
    assert!(changed > 1000, "only {changed} tiles changed");
    for row in 0..MAP_HEIGHT {
        for column in 0..MAP_WIDTH {
            assert!(
                !save.is_hidden(&england, row, column).unwrap(),
                "{row},{column}"
            );
        }
    }

    // Only the hidden bytes change, and only by clearing England's bit.
    let diffs: Vec<usize> = (0..original.len())
        .filter(|&i| original[i] != save.bytes()[i])
        .collect();
    assert_eq!(diffs.len(), changed);
    for i in diffs {
        assert_eq!(save.bytes()[i], original[i] & !0x02, "byte {i:#x}");
    }

    assert_eq!(save.explore_map(&england).unwrap(), 0);
}

#[test]
fn command_line_explore() {
    let dir = std::env::temp_dir().join(format!("imp-test-explore-{}", std::process::id()));
    fs::create_dir_all(&dir).unwrap();
    let file = dir.join("cuzco.imp");
    fs::copy(example_path("cuzco-before-exploring.imp"), &file).unwrap();

    let out = Command::new(env!("CARGO_BIN_EXE_imp"))
        .args(["explore", file.to_str().unwrap()])
        .output()
        .unwrap();
    assert!(
        out.status.success(),
        "{}",
        String::from_utf8_lossy(&out.stderr)
    );
    assert!(dir.join("cuzco.imp.bak").exists());
    let save = Save::from_bytes(fs::read(&file).unwrap()).unwrap();
    let england = save.player().unwrap();
    assert!(!save.is_hidden(england, 0, 0).unwrap());

    fs::remove_dir_all(&dir).unwrap();
}
