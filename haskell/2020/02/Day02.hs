module Day02 where

data Interval = Interval {
    a :: Int,
    b :: Int
}

data Policy = Policy {
    interval :: Interval,
    char :: Char
}

data Input = Input {
    policy :: Policy,
    password :: String
}

count :: Char -> String -> Int
count _ [] = 0
count c (a:p) | c == a = 1 + count c p
count c (_:p) = count c p

accept :: Input -> Bool
accept (Input (Policy inter c) pass) = (a inter) <= countChar && countChar <= (b inter) where countChar = count c pass

part1 :: [Input] -> Int
part1 inputs = foldr (\x acc -> if accept x then 1 + acc else acc) 0 inputs

foldleft :: (a -> b -> b) -> b -> [a] -> b
foldleft _ acc [] = acc
foldleft f acc (a:q) = foldleft f (f a acc) q

accept2 :: Input -> Bool
accept2 (Input (Policy inter c) pass) = (c1 == c || c2 == c) && c1 /= c2 where i1 = a inter - 1
                                                                               i2 = b inter - 1
                                                                               c1 = pass!!(i1)
                                                                               c2 = pass!!(i2)

part2 :: [Input] -> Int
part2 inputs = length (filter accept2 inputs)