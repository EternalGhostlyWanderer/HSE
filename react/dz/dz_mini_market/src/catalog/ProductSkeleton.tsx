import styled from 'styled-components';
import {Card, CardBody, CardFooter, Skeleton} from '../ui';

const Media = styled(Skeleton)`
    aspect-ratio: 4 / 3;
    height: auto;
    border-radius: 0;
`;

export function ProductSkeleton() {
    return (
        <Card aria-hidden>
            <Media/>
            <CardBody>
                <Skeleton $width="40%" $height="18px" $round/>
                <Skeleton $width="80%" $height="20px"/>
            </CardBody>
            <CardFooter>
                <Skeleton $width="35%" $height="24px"/>
                <Skeleton $width="96px" $height="32px"/>
            </CardFooter>
        </Card>
    );
}
