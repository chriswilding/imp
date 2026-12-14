use std::fs;
use std::io::Write;
use std::path::{Path, PathBuf};

use anyhow::{Context, Result, bail};
use clap::{Args, Parser, Subcommand};

use imp::save::{Layout, MAX_MONEY, MAX_RESOURCE, Nation, RESOURCES, Save};

/// Imp is an Imperialism 2 saved game editor.
///
/// It can show and change the money and resources of the nation you are
/// playing in a saved game.
#[derive(Parser)]
#[command(version)]
struct Cli {
    #[command(subcommand)]
    command: Command,
}

#[derive(Subcommand)]
enum Command {
    /// Show the money and resources in a saved game.
    Show {
        /// The saved game, such as slot0.imp.
        file: PathBuf,
        #[command(flatten)]
        target: Target,
    },
    /// Change the money and resources in a saved game.
    ///
    /// Only the values you name are changed. Unless --output is given, the
    /// file is changed in place and the original is first copied to
    /// <FILE>.bak.
    Set(SetArgs),
    /// Reveal the minerals hidden on the map, as if your explorers had
    /// prospected every hill, mountain, swamp and desert.
    ///
    /// Unless --output is given, the file is changed in place and the
    /// original is first copied to <FILE>.bak.
    Reveal {
        /// The saved game, such as slot0.imp.
        file: PathBuf,
        #[command(flatten)]
        output: OutputArgs,
    },
    /// Uncover the whole map, land and sea, as if your explorers and ships
    /// had been everywhere.
    ///
    /// Unless --output is given, the file is changed in place and the
    /// original is first copied to <FILE>.bak.
    Explore {
        /// The saved game, such as slot0.imp.
        file: PathBuf,
        #[command(flatten)]
        output: OutputArgs,
    },
}

#[derive(Args)]
struct OutputArgs {
    /// Write the changed game here instead of changing FILE.
    #[arg(short, long, value_name = "PATH")]
    output: Option<PathBuf>,
    /// Do not copy the original to <FILE>.bak before changing it in place.
    #[arg(long)]
    no_backup: bool,
}

#[derive(Args)]
struct Target {
    /// The nation to show or edit. Defaults to the nation the player is
    /// playing. Other nations can be shown but not changed.
    #[arg(long, value_name = "NATION")]
    country: Option<String>,
}

#[derive(Args)]
struct SetArgs {
    /// The saved game, such as slot0.imp.
    file: PathBuf,
    #[command(flatten)]
    target: Target,
    #[command(flatten)]
    output: OutputArgs,
    /// The amount of money.
    #[arg(long, value_name = "AMOUNT", value_parser = clap::value_parser!(u32).range(0..=MAX_MONEY as i64))]
    money: Option<u32>,
    /// Set every resource to this amount. Named resources override it.
    #[arg(long, value_name = "AMOUNT", value_parser = resource_amount)]
    all_resources: Option<u16>,
    #[command(flatten)]
    resources: ResourceArgs,
}

fn resource_amount(s: &str) -> Result<u16, String> {
    let n: u16 = s
        .parse()
        .map_err(|_| format!("{s:?} is not a whole number from 0 to {MAX_RESOURCE}"))?;
    if n > MAX_RESOURCE {
        return Err(format!("must be at most {MAX_RESOURCE}"));
    }
    Ok(n)
}

macro_rules! resource_args {
    ($($field:ident: $label:literal),* $(,)?) => {
        /// One optional flag per resource, in the order the game stores them.
        #[derive(Args)]
        #[command(next_help_heading = "Resources")]
        struct ResourceArgs {
            $(
                #[arg(long, value_name = "AMOUNT", value_parser = resource_amount, help = concat!("The amount of ", $label))]
                $field: Option<u16>,
            )*
        }

        impl ResourceArgs {
            fn values(&self) -> [Option<u16>; RESOURCES.len()] {
                [$(self.$field),*]
            }
        }
    };
}

resource_args!(
    wool: "wool",
    timber: "timber",
    tin: "tin",
    copper: "copper",
    iron_ore: "iron ore",
    coal: "coal",
    cotton: "cotton",
    sugar_cane: "sugar cane",
    tobacco: "tobacco",
    fur: "fur",
    horses: "horses",
    fabric: "fabric",
    lumber: "lumber",
    paper: "paper",
    bronze: "bronze",
    cast_iron: "cast iron",
    steel: "steel",
    refined_sugar: "refined sugar",
    cigars: "cigars",
    hats: "hats",
    grain: "grain",
    fish: "fish",
    livestock: "livestock",
);

fn main() {
    if let Err(err) = run(Cli::parse()) {
        eprintln!("imp: {err:#}");
        std::process::exit(1);
    }
}

fn run(cli: Cli) -> Result<()> {
    match cli.command {
        Command::Show { file, target } => {
            let save = load(&file)?;
            let nation = pick(&save, &target)?;
            let layout = save.layout(nation)?;
            print_state(&save, nation, layout);
            Ok(())
        }
        Command::Set(args) => set(args),
        Command::Reveal { file, output } => {
            let mut save = load(&file)?;
            let nation = save.player()?.clone();
            let changed = save.reveal_resources(&nation)?;
            if changed == 0 {
                println!(
                    "{} has already prospected every hill, mountain, swamp and desert; nothing to change",
                    nation.name
                );
                return Ok(());
            }
            let out = write_save(&file, &output, save.bytes())?;
            println!(
                "Marked {changed} hill, mountain, swamp and desert tiles as prospected by {} in {}",
                nation.name,
                out.display()
            );
            Ok(())
        }
        Command::Explore { file, output } => {
            let mut save = load(&file)?;
            let nation = save.player()?.clone();
            let changed = save.explore_map(&nation)?;
            if changed == 0 {
                println!(
                    "{} can already see the whole map; nothing to change",
                    nation.name
                );
                return Ok(());
            }
            let out = write_save(&file, &output, save.bytes())?;
            println!(
                "Uncovered {changed} tiles for {} in {}",
                nation.name,
                out.display()
            );
            Ok(())
        }
    }
}

fn set(args: SetArgs) -> Result<()> {
    let mut changes = args.resources.values();
    if let Some(all) = args.all_resources {
        for c in changes.iter_mut() {
            c.get_or_insert(all);
        }
    }
    if args.money.is_none() && changes.iter().all(Option::is_none) {
        bail!("nothing to change; give --money, --all-resources or a resource such as --wool");
    }

    let mut save = load(&args.file)?;
    let nation = pick(&save, &args.target)?.clone();
    if !nation.is_player {
        bail!(
            "{} is a computer nation; only the nation you are playing can be changed",
            nation.name
        );
    }
    let layout = save.layout(&nation)?;
    let before_money = save.money(layout);
    let before = save.resources(layout);

    if let Some(money) = args.money {
        save.set_money(layout, money)?;
    }
    for (i, amount) in changes.iter().enumerate() {
        if let Some(amount) = amount {
            save.set_resource(layout, i, *amount)?;
        }
    }

    let out = write_save(&args.file, &args.output, save.bytes())?;

    println!("Changed {} in {}:", nation.name, out.display());
    let after_money = save.money(layout);
    if after_money != before_money {
        println!(
            "  Money: ${} -> ${}",
            thousands(before_money),
            thousands(after_money)
        );
    }
    let after = save.resources(layout);
    for (i, r) in RESOURCES.iter().enumerate() {
        if before[i] != after[i] {
            println!("  {}: {} -> {}", r.label, before[i], after[i]);
        }
    }
    Ok(())
}

/// Writes the changed game where `output` says, backing up `file` first when
/// it is changed in place. Returns where the game was written.
fn write_save(file: &Path, output: &OutputArgs, bytes: &[u8]) -> Result<PathBuf> {
    let out = output.output.clone().unwrap_or_else(|| file.to_path_buf());
    if output.output.is_none() && !output.no_backup {
        let backup = backup_path(file);
        fs::copy(file, &backup)
            .with_context(|| format!("could not back up to {}", backup.display()))?;
        println!("Backed up the original to {}", backup.display());
    }
    write_atomically(&out, bytes)?;
    Ok(out)
}

fn load(path: &Path) -> Result<Save> {
    let data = fs::read(path).with_context(|| format!("could not read {}", path.display()))?;
    Save::from_bytes(data).with_context(|| format!("could not open {}", path.display()))
}

fn pick<'a>(save: &'a Save, target: &Target) -> Result<&'a Nation> {
    match &target.country {
        Some(name) => save.nation(name),
        None => save.player(),
    }
}

fn print_state(save: &Save, nation: &Nation, layout: Layout) {
    let who = if nation.is_player {
        "Playing as"
    } else {
        "Nation:"
    };
    println!("{who} {}", nation.name);
    println!("Money: ${}", thousands(save.money(layout)));
    println!("Resources:");
    for (r, amount) in RESOURCES.iter().zip(save.resources(layout)) {
        println!("  {:<15} {:>5}   (--{})", r.label, amount, r.key);
    }
}

fn backup_path(file: &Path) -> PathBuf {
    let mut name = file.as_os_str().to_owned();
    name.push(".bak");
    PathBuf::from(name)
}

/// Writes to a temporary file next to `path`, then renames it into place, so
/// that a failed write never leaves a half-written save.
fn write_atomically(path: &Path, bytes: &[u8]) -> Result<()> {
    let mut tmp = path.as_os_str().to_owned();
    tmp.push(".imp-tmp");
    let tmp = PathBuf::from(tmp);
    let result = (|| {
        let mut f = fs::File::create(&tmp)?;
        f.write_all(bytes)?;
        f.sync_all()?;
        fs::rename(&tmp, path)
    })();
    if result.is_err() {
        let _ = fs::remove_file(&tmp);
    }
    result.with_context(|| format!("could not write {}", path.display()))
}

fn thousands(n: u32) -> String {
    let digits = n.to_string();
    let mut out = String::new();
    for (i, c) in digits.chars().enumerate() {
        if i > 0 && (digits.len() - i).is_multiple_of(3) {
            out.push(',');
        }
        out.push(c);
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;
    use clap::CommandFactory;

    #[test]
    fn cli_is_valid() {
        Cli::command().debug_assert();
    }

    #[test]
    fn resource_flags_match_resource_keys() {
        let cmd = Cli::command();
        let set = cmd.find_subcommand("set").unwrap();
        for r in RESOURCES {
            assert!(
                set.get_arguments().any(|a| a.get_long() == Some(r.key)),
                "no --{} flag",
                r.key
            );
        }
    }

    #[test]
    fn formats_thousands() {
        assert_eq!(thousands(0), "0");
        assert_eq!(thousands(800), "800");
        assert_eq!(thousands(50800), "50,800");
        assert_eq!(thousands(2147483647), "2,147,483,647");
    }
}
