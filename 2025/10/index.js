const { init } = require("z3-solver");

const input = require("fs").readFileSync("inputs/2025/10.txt").toString();
//input = `[.##.] (3) (1,3) (2) (2,3) (0,2) (0,1) {3,5,4,7}
//[...#.] (0,2,3,4) (2,3) (0,4) (0,1,2) (1,2,3,4) {7,5,12,7,2}
//[.###.#] (0,1,2,3,4) (0,3,4) (0,1,2,4,5) (1,2) {10,11,11,5,10,5}`

console.log(input)

async function execute() {
  sum = 0
  for (line of input.split("\n")) {
    compontents = line.split(" ")
    console.log(compontents)
    const goal = compontents.at(-1).replace("{", "").replace("}", "").split(",").map((n) => parseInt(n, 10))
    const buttons = []
    for (let i = 1; i < compontents.length - 1; i++) {
      buttons.push(compontents[i].replace("(", "").replace(")", "").split(",").map((n) => parseInt(n, 10)))
    }
    console.log(goal)
    console.log(buttons)
    const { Context } = await init();
    const Z3 = Context("main");

    variables = []
    equations = []
    buttons.forEach((_, index) => {
      variables.push(Z3.Int.const("x" + index))
      equations.push(variables[index].ge(Z3.Int.val(0)))
    })
    goal.forEach((g, index) => {
      let sumExpr = Z3.Int.val(0)
      buttons.forEach((button, buttonIndex) => {
        if (button.includes(index)) {
          console.log("Adding variable x" + buttonIndex + " to goal " + index)
          sumExpr = sumExpr.add(variables[buttonIndex])
        }
      })
      equations.push(Z3.Int.val(g).eq(sumExpr))
    })
    equations.forEach((eq) => console.log(eq.toString()))
    minTarget = Math.max(...goal)
    for (let target = minTarget; target < 100000; target++) {
      const solver = new Z3.Solver();
      solver.add(Z3.And(...equations))
      totalExpr = variables.reduce((acc, v) => acc.add(v), Z3.Int.val(0)).eq(Z3.Int.val(target))
      console.log("Adding totalExpr: " + totalExpr.toString())
      solver.add(totalExpr)
      if (await solver.check() == "sat") {
        console.log("Solution found for target " + target)
        sum += target
        break
      }
    }
  }
  console.log(sum)

  //  const px = Z3.Int.const("px");
  //  const py = Z3.Int.const("py");
  //  const pz = Z3.Int.const("pz");
  //
  //  const vx = Z3.Int.const("vx");
  //  const vy = Z3.Int.const("vy");
  //  const vz = Z3.Int.const("vz");
  //
  //  const t1 = Z3.Int.const("t1");
  //  const t2 = Z3.Int.const("t2");
  //  const t3 = Z3.Int.const("t3");
  //
  //  const equations = [];
  //
  //  equations.push(
  //    px.add(t1.mul(vx)).eq(t1.mul(p1.vel[0]).add(p1.pos[0]))
  //  );
  //  equations.push(
  //    py.add(t1.mul(vy)).eq(t1.mul(p1.vel[1]).add(p1.pos[1]))
  //  );
  //  equations.push(
  //    pz.add(t1.mul(vz)).eq(t1.mul(p1.vel[2]).add(p1.pos[2]))
  //  );
  //
  //  equations.push(
  //    px.add(t2.mul(vx)).eq(t2.mul(p2.vel[0]).add(p2.pos[0]))
  //  );
  //  equations.push(
  //    py.add(t2.mul(vy)).eq(t2.mul(p2.vel[1]).add(p2.pos[1]))
  //  );
  //  equations.push(
  //    pz.add(t2.mul(vz)).eq(t2.mul(p2.vel[2]).add(p2.pos[2]))
  //  );
  //
  //  equations.push(
  //    px.add(t3.mul(vx)).eq(t3.mul(p3.vel[0]).add(p3.pos[0]))
  //  );
  //  equations.push(
  //    py.add(t3.mul(vy)).eq(t3.mul(p3.vel[1]).add(p3.pos[1]))
  //  );
  //  equations.push(
  //    pz.add(t3.mul(vz)).eq(t3.mul(p3.vel[2]).add(p3.pos[2]))
  //  );
  //

  process.exit(0);
}

execute();

