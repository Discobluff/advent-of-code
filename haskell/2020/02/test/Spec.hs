module Main where

import Day02 (part1)
import Day02 (part2)
import Parse

import Control.Monad (unless)
import System.Exit (exitFailure)

testExample1 :: IO ()
testExample1 = do
    txt <- readFile "test.txt"
    inputs <- either (fail . show) pure (parse txt)
    let ok = part1 inputs == 2
    putStrLn (if ok then "ok example day02 part1" else "FAIL example day02 part1")
    unless ok exitFailure

testExample2 :: IO ()
testExample2 = do
    txt <- readFile "test.txt"
    inputs <- either (fail . show) pure (parse txt)
    let ok = part2 inputs == 1
    putStrLn (if ok then "ok example day02 part2" else "FAIL example day02 part2")
    unless ok exitFailure

testInput1 :: IO ()
testInput1 = do
    txt <- readFile "input.txt"
    inputs <- either (fail . show) pure (parse txt)
    let ok = part1 inputs == 506
    putStrLn (if ok then "ok         day02 part1" else "FAIL day02 part1")
    unless ok exitFailure

testInput2 :: IO ()
testInput2 = do
    txt <- readFile "input.txt"
    inputs <- either (fail . show) pure (parse txt)
    let ok = part2 inputs == 443
    putStrLn (if ok then "ok         day02 part2" else "FAIL day02 part2")
    unless ok exitFailure

main :: IO ()
main = do
    testExample1
    testExample2
    testInput1
    testInput2
