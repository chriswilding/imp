//! Checks the editor against the example saves described in examples/EXAMPLES.md.

use std::fs;
use std::path::PathBuf;
use std::process::Command;

use imp::save::{RESOURCES, Save};

struct Example {
    file: &'static str,
    nation: &'static str,
    money: u32,
    /// In the order of examples/EXAMPLES.md, which lists livestock before fish.
    resources: [u16; 23],
}

const EXAMPLES: [Example; 5] = [
    Example {
        file: "slot0.imp",
        nation: "England",
        money: 50_800,
        resources: [
            12, 27, 8, 8, 40, 0, 0, 0, 0, 0, 6, 4, 20, 10, 12, 15, 0, 0, 0, 0, 107, 36, 65,
        ],
    },
    Example {
        file: "slot1.imp",
        nation: "France",
        money: 23_200,
        resources: [
            8, 16, 7, 7, 30, 0, 0, 0, 0, 0, 8, 4, 10, 9, 8, 12, 0, 0, 0, 0, 52, 14, 36,
        ],
    },
    Example {
        file: "slot2.imp",
        nation: "Holland",
        money: 11_100,
        resources: [
            4, 22, 6, 6, 18, 0, 0, 0, 0, 0, 6, 5, 5, 5, 4, 9, 0, 0, 0, 0, 29, 10, 18,
        ],
    },
    Example {
        file: "slot3.imp",
        nation: "Spain",
        money: 8_000,
        resources: [
            2, 12, 3, 3, 15, 0, 0, 0, 0, 0, 7, 6, 5, 2, 2, 5, 0, 0, 0, 0, 17, 7, 13,
        ],
    },
    // A later game, in which the warehouse is further from the treasury.
    Example {
        file: "slot0-explored.imp",
        nation: "England",
        money: 605_086,
        resources: [
            9953, 9889, 9966, 9932, 9873, 9995, 9999, 9879, 9999, 9999, 9998, 9999, 9947, 9971,
            9999, 9975, 9999, 9932, 9999, 9999, 9983, 9999, 9740,
        ],
    },
];

/// The resource names in the order EXAMPLES.md lists them.
const EXAMPLES_ORDER: [&str; 23] = [
    "wool",
    "timber",
    "tin",
    "copper",
    "iron-ore",
    "coal",
    "cotton",
    "sugar-cane",
    "tobacco",
    "fur",
    "horses",
    "fabric",
    "lumber",
    "paper",
    "bronze",
    "cast-iron",
    "steel",
    "refined-sugar",
    "cigars",
    "hats",
    "grain",
    "livestock",
    "fish",
];

fn example_path(file: &str) -> PathBuf {
    PathBuf::from(env!("CARGO_MANIFEST_DIR"))
        .join("examples")
        .join(file)
}

fn load(file: &str) -> Save {
    Save::from_bytes(fs::read(example_path(file)).unwrap()).unwrap()
}

fn expected(example: &Example, key: &str) -> u16 {
    let i = EXAMPLES_ORDER.iter().position(|k| *k == key).unwrap();
    example.resources[i]
}

#[test]
fn finds_the_player_money_and_resources() {
    for ex in &EXAMPLES {
        let save = load(ex.file);
        let player = save.player().unwrap();
        assert_eq!(player.name, ex.nation, "{}", ex.file);
        let layout = save.layout(player).unwrap();
        assert_eq!(save.money(layout), ex.money, "{}", ex.file);
        let resources = save.resources(layout);
        for (r, amount) in RESOURCES.iter().zip(resources) {
            assert_eq!(amount, expected(ex, r.key), "{} {}", ex.file, r.key);
        }
    }
}

#[test]
fn finds_all_six_great_powers() {
    for ex in &EXAMPLES {
        let save = load(ex.file);
        let names: Vec<_> = save.nations().iter().map(|n| n.name.as_str()).collect();
        assert_eq!(
            names,
            [
                "France", "England", "Sweden", "Holland", "Portugal", "Spain"
            ],
            "{}",
            ex.file
        );
        assert_eq!(save.nations().iter().filter(|n| n.is_player).count(), 1);
    }
}

#[test]
fn finds_every_great_power_warehouse() {
    // In slot2.imp Sweden has the same money as the player, so searching for
    // the value alone would find the wrong nation.
    for ex in &EXAMPLES {
        let save = load(ex.file);
        for nation in save.nations() {
            assert!(save.layout(nation).is_ok(), "{} {}", ex.file, nation.name);
        }
    }
}

#[test]
fn command_line_refuses_to_change_computer_nations() {
    let dir = std::env::temp_dir().join(format!("imp-test-ai-{}", std::process::id()));
    fs::create_dir_all(&dir).unwrap();
    let file = dir.join("slot2.imp");
    fs::copy(example_path("slot2.imp"), &file).unwrap();
    let out = Command::new(env!("CARGO_BIN_EXE_imp"))
        .args([
            "set",
            file.to_str().unwrap(),
            "--country",
            "Sweden",
            "--money",
            "1",
        ])
        .output()
        .unwrap();
    assert!(!out.status.success());
    assert_eq!(
        fs::read(&file).unwrap(),
        fs::read(example_path("slot2.imp")).unwrap()
    );
    fs::remove_dir_all(&dir).unwrap();
}

#[test]
fn edits_change_only_the_named_bytes() {
    for ex in &EXAMPLES {
        let original = fs::read(example_path(ex.file)).unwrap();
        let mut save = Save::from_bytes(original.clone()).unwrap();
        let layout = save.layout(&save.player().unwrap().clone()).unwrap();
        save.set_money(layout, 1_234_567).unwrap();
        for i in 0..RESOURCES.len() {
            save.set_resource(layout, i, 500 + i as u16).unwrap();
        }

        let reread = Save::from_bytes(save.bytes().to_vec()).unwrap();
        let layout2 = reread.layout(reread.player().unwrap()).unwrap();
        assert_eq!(layout, layout2);
        assert_eq!(reread.money(layout2), 1_234_567);
        let resources = reread.resources(layout2);
        for (i, amount) in resources.iter().enumerate() {
            assert_eq!(*amount, 500 + i as u16);
        }

        assert_eq!(original.len(), save.bytes().len());
        let changed: Vec<usize> = (0..original.len())
            .filter(|&i| original[i] != save.bytes()[i])
            .collect();
        let allowed = |i: usize| {
            (layout.money..layout.money + 4).contains(&i)
                || (layout.resources..layout.resources + 46).contains(&i)
        };
        assert!(changed.iter().all(|&i| allowed(i)), "{}", ex.file);
    }
}

#[test]
fn rejects_values_out_of_range() {
    let mut save = load("slot0.imp");
    let layout = save.layout(&save.player().unwrap().clone()).unwrap();
    assert!(save.set_money(layout, u32::MAX).is_err());
    // 6,710,886 breaks the research spending buttons in game.
    assert!(save.set_money(layout, 6_710_886).is_err());
    assert!(save.set_money(layout, 5_368_711).is_err());
    assert!(save.set_money(layout, 5_368_710).is_ok());
    assert!(save.set_resource(layout, 0, 40_000).is_err());
}

#[test]
fn rejects_files_that_are_not_saves() {
    assert!(Save::from_bytes(b"not a save".to_vec()).is_err());
    assert!(Save::from_bytes(Vec::new()).is_err());
}

#[test]
fn command_line_set_and_show() {
    let dir = std::env::temp_dir().join(format!("imp-test-{}", std::process::id()));
    fs::create_dir_all(&dir).unwrap();
    let file = dir.join("slot0.imp");
    fs::copy(example_path("slot0.imp"), &file).unwrap();

    let out = Command::new(env!("CARGO_BIN_EXE_imp"))
        .args([
            "set",
            file.to_str().unwrap(),
            "--money",
            "99999",
            "--all-resources",
            "50",
            "--coal",
            "7",
        ])
        .output()
        .unwrap();
    assert!(
        out.status.success(),
        "{}",
        String::from_utf8_lossy(&out.stderr)
    );
    assert_eq!(
        fs::read(dir.join("slot0.imp.bak")).unwrap(),
        fs::read(example_path("slot0.imp")).unwrap()
    );

    let out = Command::new(env!("CARGO_BIN_EXE_imp"))
        .args(["show", file.to_str().unwrap()])
        .output()
        .unwrap();
    let text = String::from_utf8(out.stdout).unwrap();
    assert!(text.contains("Playing as England"), "{text}");
    assert!(text.contains("Money: $99,999"), "{text}");
    assert!(text.contains("Coal                7"), "{text}");
    assert!(text.contains("Wool               50"), "{text}");

    let out = Command::new(env!("CARGO_BIN_EXE_imp"))
        .args(["set", file.to_str().unwrap()])
        .output()
        .unwrap();
    assert!(!out.status.success());

    fs::remove_dir_all(&dir).unwrap();
}
